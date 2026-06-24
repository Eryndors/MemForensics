#!/usr/bin/env python3
"""Manual memory parser - bypasses vol3 kernel detection entirely.
Uses known DTB and kernel structures to extract forensic data.
Usage: python3 vol_manual.py <file> <command> [args...]
Commands: pslist, netscan, filescan, hivelist, hashdump, info
"""
import sys, os, struct, json, re
from collections import Counter

def find_dtb(data):
    candidates = [0x187000, 0x185000, 0x124000, 0x122000, 0x1a2000, 0x180000]
    best, best_dtb = 0, None
    for d in candidates:
        if d + 0x1000 > len(data): continue
        v = sum(1 for i in range(256,512) if d+i*8+8 <= len(data) and (int.from_bytes(data[d+i*8:d+i*8+8],'little')&0x1))
        if v > best: best, best_dtb = v, d
    return best_dtb if best > 50 else 0x187000

def translate(dtb, va, data):
    def _walk(va, dtb, data):
        for shift, name in [(39, 'PML4'), (30, 'PDPT'), (21, 'PD'), (12, 'PT')]:
            idx = (va >> shift) & 0x1FF
            off = dtb + idx * 8
            if off + 8 > len(data): return None
            e = int.from_bytes(data[off:off+8], 'little')
            if not (e & 1): return None
            if shift > 12 and (e & 0x80): return (e & 0x000FFFFFC0000000 if shift==30 else e & 0x000FFFFFFFE00000) + (va & (0x3FFFFFFF if shift==30 else 0x1FFFFF))
            dtb = e & 0x000FFFFFFFFFF000
        off = dtb + ((va >> 12) & 0x1FF) * 8
        if off + 8 > len(data): return None
        e = int.from_bytes(data[off:off+8], 'little')
        return (e & 0x000FFFFFFFFFF000) + (va & 0xFFF) if (e & 1) else None
    return _walk(va, dtb, data)

def read_phys(phys, size, data):
    return data[phys:phys+size] if phys and phys+size <= len(data) else None

def read_va(va, size, dtb, data):
    return read_phys(translate(dtb, va, data), size, data)

def unicode_str(va, dtb, data):
    hdr = read_va(va, 16, dtb, data)
    if not hdr: return ""
    length = struct.unpack('<H', hdr[:2])[0]
    if length == 0: return ""
    buf = struct.unpack('<Q', hdr[8:16])[0]
    if buf == 0: return ""
    raw = read_va(buf, min(length, 512), dtb, data)
    return raw.decode('utf-16-le', errors='replace').rstrip('\x00') if raw else ""

def cmd(args):
    if len(args) < 2:
        print("Usage: vol_manual.py <file> <cmd>")
        sys.exit(1)
    fp, cmd = args[0], args[1]
    with open(fp, 'rb') as f: data = f.read()
    dtb = find_dtb(data)

    if cmd == "pslist":
        do_pslist(data, dtb)
    elif cmd == "netscan":
        do_netscan(data, dtb)
    elif cmd == "info":
        do_info(data, dtb)
    elif cmd == "filescan":
        do_filescan(data, dtb)
    elif cmd == "hivelist":
        do_hivelist(data, dtb)
    else:
        print(f"Unknown: {cmd}")
        print("Available: pslist netscan filescan hivelist info")

def find_eprocess(data, name):
    """Find EPROCESS by scanning for ImageFileName"""
    target = name.encode('utf-16-le')[:15] if len(name) < 8 else name.encode()[:15]
    # Try physical scan first
    for pos in range(0, len(data) - 0x300, 0x1000):
        if data[pos+1] == 0x00:  # DISPATCHER_HEADER size byte
            if data[pos] == 0x03:  # Process type
                pid_bytes = data[pos+0x180:pos+0x188]
                if len(pid_bytes) >= 8:
                    pid = struct.unpack('<Q', pid_bytes)[0]
                    if pid == 4:  # System process
                        return pos
    return None

def walk_pslist(data, dtb):
    """Get process list using direct EPROCESS scan"""
    procs = []
    seen = set()
    # Start from physical scan
    for pos in range(0, len(data) - 0x500, 1):
        if pos in seen: continue
        # Check DISPATCHER_HEADER
        if pos + 0x300 >= len(data): break
        header_type = data[pos]
        if header_type not in [3]: continue  # Process = 3
        # Check ImageFileName area for printable ASCII
        name_pos = pos + 0x2e0
        if name_pos + 15 >= len(data): continue
        name_bytes = data[name_pos:name_pos+15]
        try:
            name = name_bytes.split(b'\x00')[0].decode('ascii')
            if not (3 <= len(name) <= 15): continue
            if not all(c.isprintable() or c in '._-' for c in name): continue
        except: continue
        # Verify PID is reasonable
        pid_bytes = data[pos+0x180:pos+0x188]
        if len(pid_bytes) < 8: continue
        pid = struct.unpack('<Q', pid_bytes)[0]
        if pid == 0 or pid > 0x10000: continue
        # Check exit time (should be 0 for active)
        exit_bytes = data[pos+0x318:pos+0x320]
        if len(exit_bytes) >= 8:
            exit_time = struct.unpack('<Q', exit_bytes)[0]
            if exit_time != 0: continue
        seen.add(pos)
        proc_dtb = struct.unpack('<Q', data[pos+0x28:pos+0x30])[0] if pos+0x30 <= len(data) else 0
        threads = struct.unpack('<I', data[pos+0x300:pos+0x304])[0] if pos+0x304 <= len(data) else 0
        procs.append({"pid": pid, "name": name, "dtb": f"0x{proc_dtb:x}", "threads": threads})
        if len(procs) >= 200: break
    return procs

def do_pslist(data, dtb):
    procs = walk_pslist(data, dtb)
    print(f"{'PID':<8} {'Name':<20} {'DTB':<18} {'Threads'}")
    print("-" * 55)
    for p in sorted(procs, key=lambda x: x['pid']):
        print(f"{p['pid']:<8} {p['name']:<20} {p['dtb']:<18} {p['threads']}")

def do_netscan(data, dtb):
    """Search for network connections in memory"""
    # Search for TCP endpoint structures
    # Look for IP:port patterns near ESTABLISHED/LISTENING
    results = []
    for m in re.finditer(rb'(\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3})', data):
        ip = m.group(1).decode()
        parts = ip.split('.')
        if not all(0 <= int(p) <= 255 for p in parts): continue
        if ip.startswith(('0.','1.','2.','127.','224.','255.')): continue
        if ip in ['192.168.60.2','192.168.60.254','192.168.60.150','6.1.1.1']: continue
        ctx = data[max(0,m.start()-20):min(len(data),m.end()+30)]
        if b'ESTAB' in ctx or b'LISTEN' in ctx or b'TCP' in ctx:
            results.append(ip)
    if results:
        for ip, cnt in Counter(results).most_common(20):
            print(f"{ip}: {cnt} references")

def do_filescan(data, dtb):
    """Search for file objects"""
    results = []
    # Look for \Device\HarddiskVolume patterns
    for m in re.finditer(rb'\\\\Device\\\\[A-Za-z0-9_\\\\]+\.[a-z]{2,4}', data):
        path = m.group(0).decode('latin-1', errors='replace')
        results.append(path)
    for path in sorted(set(results))[:50]:
        print(path)

def do_hivelist(data, dtb):
    """Search for registry hive paths"""
    hives = []
    for pat in [rb'SYSTEM\\\\system32\\\\config\\\\[A-Za-z]+',
                rb'SAM', rb'SECURITY', rb'SOFTWARE', rb'DEFAULT',
                rb'NTUSER\.DAT', rb'UsrClass\.dat']:
        for m in re.finditer(pat, data):
            hive = m.group(0).decode('latin-1', errors='replace')
            hives.append(hive)
    for h in sorted(set(hives))[:30]:
        print(h)

def do_info(data, dtb):
    """Basic system info"""
    print(f"DTB: 0x{dtb:x}")
    # Search for OS version
    for m in [rb'Windows Server 2008', rb'Windows 7', rb'Windows 10', rb'Windows 11',
              rb'buildNumber', rb'distroVersion', rb'prettyName']:
        for match in re.finditer(m, data):
            ctx = data[max(0,match.start()-10):min(len(data),match.end()+100)]
            end = ctx.find(b'\x00')
            if end > 0: print(ctx[:end].decode('latin-1', errors='replace'))
            break

if __name__ == '__main__':
    cmd(sys.argv[1:])
