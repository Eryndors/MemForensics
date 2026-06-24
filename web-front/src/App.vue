<template>
  <div class="app">
    <header class="topbar">
      <div class="top-left">
        <svg class="logo-icon" viewBox="0 0 32 32" width="22" height="22"><rect x="2" y="2" width="28" height="28" rx="6" fill="currentColor" opacity=".12"/><rect x="6" y="6" width="20" height="20" rx="4" fill="currentColor" opacity=".3"/><circle cx="16" cy="14" r="5" fill="currentColor"/><rect x="9" y="21" width="14" height="3" rx="1.5" fill="currentColor" opacity=".6"/></svg>
        <span class="logo-text">MemForensics</span>
      </div>
      <div class="top-right">
        <div class="conn-status" :class="{on:online}" :title="online?'后端已连接':'后端断开'">
          <span class="cs-dot"></span>
          <span class="cs-label">{{ online ? '在线' : '离线' }}</span>
        </div>
        <button class="theme-btn" @click="showThemes=!showThemes" title="切换主题">
          <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="5"/><path d="M12 1v2M12 21v2M4.22 4.22l1.42 1.42M18.36 18.36l1.42 1.42M1 12h2M21 12h2M4.22 19.78l1.42-1.42M18.36 5.64l1.42-1.42"/></svg>
        </button>
      </div>
    </header>

    <Teleport to="body">
      <div class="theme-panel" v-if="showThemes" @click.self="showThemes=false">
        <div class="theme-panel-inner">
          <div class="theme-title">选择主题</div>
          <div class="theme-grid">
            <div v-for="t in themes" :key="t.name" class="theme-card" :class="{sel:theme===t.name}" @click="setTheme(t.name)" :style="{background:t.bg}">
              <div class="tc-preview">
                <span class="tcp-dot" :style="{background:t.ac}"></span>
                <span class="tcp-dot" :style="{background:t.gr}"></span>
                <span class="tcp-dot" :style="{background:t.rd}"></span>
              </div>
              <span class="tc-name" :style="{color:t.tx}">{{ t.label }}</span>
              <span v-if="theme===t.name" class="tc-check">&#10003;</span>
            </div>
          </div>
        </div>
      </div>
    </Teleport>

    <div class="main-layout">
      <aside class="sidebar">
        <!-- New Project -->
        <div class="side-section">
          <div class="section-label">添加镜像</div>
          <div class="path-row">
            <input v-model="fp" class="inp" placeholder="输入镜像路径..." @keyup.enter="addPath"/>
            <button class="btn-primary sm" @click="addPath" :disabled="!fp||busy">+</button>
          </div>
          <!-- Upload zone -->
          <div class="dropzone" :class="{dragover:drg, uploading:uploading}" @dragover.prevent="drg=true" @dragleave.prevent="drg=false" @drop.prevent="onDrop" @click="fin.click()">
            <input ref="fin" type="file" accept=".raw,.vmem,.dmp,.mem,.img,.bin,.dd" hidden @change="onPickFile"/>
            <template v-if="uploading">
              <div class="up-progress">
                <div class="up-bar-track"><div class="up-bar-fill" :style="{width: upPct+'%'}"></div></div>
                <span class="up-text">{{ upPct }}% · {{ upLabel }}</span>
              </div>
            </template>
            <template v-else-if="busy">
              <span class="spinner"></span>
            </template>
            <template v-else>
              <svg class="dz-icon" viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/></svg>
              <span>拖拽或点击上传</span>
            </template>
          </div>
          <div v-if="err" class="error-msg">{{ err }}</div>
        </div>

        <!-- Project List -->
        <div class="side-section grow">
          <div class="section-label">项目 ({{ projs.length }})</div>
          <div class="project-list">
            <div v-for="p in projs" :key="p.id" class="project-card" :class="{sel:ap?.id===p.id}" @click="open(p)">
              <div class="pc-top">
                <span class="pc-name">{{ p.filename }}</span>
                <button class="pc-del" @click.stop="del(p)" title="删除">&#10005;</button>
              </div>
              <div class="pc-meta">{{fs(p.file_size)}} &middot; {{ft(p.created_at)}}</div>
            </div>
            <div v-if="!projs.length" class="empty-hint">
              <div class="eh-icon">&#128193;</div>
              <div>还没有项目</div>
              <div class="eh-sub">输入路径或上传镜像文件</div>
            </div>
          </div>
        </div>

        <!-- Settings -->
        <details class="side-section settings-section">
          <summary class="section-label">&#9881; 设置</summary>
          <div class="settings-form">
            <label class="sf-label">Python2 路径<input v-model="cf.py2_path" class="sf-inp" placeholder="python2"/></label>
            <label class="sf-label">Python3 路径<input v-model="cf.py3_path" class="sf-inp" placeholder="python3"/></label>
            <label class="sf-label">Volatility 2<input v-model="cf.vol2_path" class="sf-inp" /></label>
            <label class="sf-label">Volatility 3<input v-model="cf.vol3_path" class="sf-inp" /></label>
            <label class="sf-label">Symbol 目录<input v-model="cf.symbol_dir" class="sf-inp" placeholder="留空使用默认"/></label>
            <button class="btn-primary s" @click="saveCf">保存设置</button>
          </div>
        </details>
      </aside>

      <!-- Main Area -->
      <main class="content" v-if="ap">
        <div class="toolbar">
          <div class="tb-left">
            <div class="tool-tabs">
              <button :class="{on:tool==='vol2'}" @click="tool='vol2';fp2()">Volatility 2</button>
              <button :class="{on:tool==='vol3'}" @click="tool='vol3';fp2()">Volatility 3</button>
            </div>
          </div>
          <div class="tb-right">
            <span class="tb-file" :title="ap.file_path">{{ ap.filename }}</span>
          </div>
        </div>

        <div class="workspace">
          <!-- Left: Plugins -->
          <div class="panel panel-left">
            <div class="panel-label">插件</div>
            <div class="category-tabs">
              <button v-for="c in cats" :key="c" :class="{on:ac===c}" @click="ac=c">{{ c }}</button>
            </div>
            <div class="plugin-grid">
              <div v-for="p in fps" :key="p.name" class="plugin-card"
                :class="{sel:sp?.name===p.name, done:taskMap[p.name]?.status==='done', error:taskMap[p.name]?.status==='error'}"
                @click="selPlugin(p)">
                <div class="pl-top">
                  <code class="pl-name">{{sn(p.name)}}</code>
                  <span v-if="taskMap[p.name]" class="pl-status" :class="taskMap[p.name].status"></span>
                </div>
                <div class="pl-desc">{{ p.description }}</div>
                <div class="pl-tags">
                  <span class="pl-tag os">{{ p.os }}</span>
                  <span v-if="p.has_output" class="pl-tag dump">dump</span>
                </div>
              </div>
            </div>

            <!-- Params -->
            <div v-if="sp?.parameters?.length" class="params-box">
              <div class="panel-label">参数</div>
              <div v-for="pm in sp.parameters" :key="pm.name" class="param-row">
                <span class="prm-label">{{ pm.description||pm.name }}</span>
                <input v-if="pm.type==='bool'" type="checkbox" v-model="pv[pm.name]"/>
                <select v-else-if="pm.type==='select'" v-model="pv[pm.name]" class="field-sm">
                  <option v-for="o in pm.options" :key="o" :value="o">{{ o }}</option>
                </select>
                <input v-else v-model="pv[pm.name]" :type="pm.type==='int'?'number':'text'" :placeholder="pm.name" class="field-sm"/>
              </div>
            </div>

            <button v-if="sp" class="btn-run" :disabled="running" @click="exec">
              <template v-if="running"><span class="spinner-sm"></span> 执行中...</template>
              <template v-else>&#9654; 执行 {{ sn(sp.name) }}</template>
            </button>
          </div>

          <!-- Right: Results -->
          <div class="panel panel-right">
            <div class="panel-header">
              <div class="ph-actions">
                <input v-if="tab==='t' && (res||er)" v-model="search" class="search-input" placeholder="搜索结果..." />
                <button v-if="tab==='t' && (res||er)" class="action-btn" @click="copyResult">{{ copied ? '&#10003; 已复制' : '&#128203; 复制' }}</button>
              </div>
              <div class="ph-tabs" v-if="ofs.length">
                <button :class="{on:tab==='t'}" @click="tab='t'">结果</button>
                <button :class="{on:tab==='f'}" @click="tab='f'">文件 ({{ofs.length}})</button>
              </div>
            </div>

            <!-- Text output -->
            <div v-show="tab==='t'" class="terminal" ref="tr">
              <div v-if="running" class="term-status">
                <span class="spinner"></span> 正在执行 {{ sn(sp?.name||'') }}...
              </div>
              <div v-else-if="!res && !er" class="term-placeholder">
                <div class="tp-icon">&#9889;</div>
                <div>选择左侧插件开始分析</div>
                <div class="tp-hint">Volatility 2 &amp; 3 双引擎支持</div>
              </div>
              <pre v-if="er" class="term-error" :class="{searchable:search}"><template v-if="search && er"><span v-for="(p,i) in highlit(er)" :key="i" :class="{hl:p.match}">{{ p.text }}</span></template><template v-else>{{ er }}</template></pre>
              <pre v-if="res" class="term-output" :class="{searchable:search}"><template v-if="search && res"><span v-for="(p,i) in highlit(res)" :key="i" :class="{hl:p.match}">{{ p.text }}</span></template><template v-else>{{ res }}</template></pre>
            </div>

            <!-- File list -->
            <div v-show="tab==='f'" class="file-list">
              <div v-for="f in ofs" :key="f.id" class="file-row">
                <span class="fr-icon">&#128196;</span>
                <span class="fr-name">{{ f.filename }}</span>
                <span class="fr-size">{{fs(f.file_size)}}</span>
                <a :href="'/api/download/'+selTask.id+'/'+f.filename" class="fr-dl" download>下载</a>
              </div>
            </div>

            <!-- Status bar -->
            <div v-if="selTask && (selTask.status==='done'||selTask.status==='error')" class="status-bar">
              <span class="sb-dot" :class="selTask.status"></span>
              {{ selTask.status==='done'?'执行完成':'执行出错' }}
              <span v-if="selTask.duration_ms"> &middot; {{selTask.duration_ms}}ms</span>
            </div>
          </div>
        </div>
      </main>

      <!-- Empty state -->
      <main class="content empty" v-else>
        <div class="empty-icon">&#128450;</div>
        <h2 class="empty-title">内存取证分析平台</h2>
        <p class="empty-desc">在左侧添加内存镜像开始分析</p>
        <div class="feature-tags">
          <span class="ftag"><b>Volatility 2</b> + <b>3</b> 双引擎</span>
          <span class="ftag">60+ 内置插件</span>
          <span class="ftag">文件导出下载</span>
          <span class="ftag">结果搜索高亮</span>
        </div>
      </main>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, nextTick } from 'vue'
import axios from 'axios'

// --- State ---
const tool = ref('vol2')
const cf = ref({vol2_path:'vol2',vol3_path:'vol',py2_path:'python2',py3_path:'python3',symbol_dir:''})
const showThemes = ref(false)
const theme = ref(localStorage.getItem('mftheme')||'dark')

// Themes
const themes = [
  {name:'dark',label:'暗夜',bg:'#0c0f16',card:'#151922',ac:'#6093e6',gr:'#3fb96b',tx:'#dde1ec',bd:'#272d3a',mu:'#6e7690',rd:'#e65555',or:'#e6a033',c2:'#1c2030',tbg:'#090c12',bg2:'#111520'},
  {name:'light',label:'极简',bg:'#f0f2f5',card:'#fff',ac:'#3b6df0',gr:'#1ca35b',tx:'#1a1d28',bd:'#e0e3e8',mu:'#8b919e',rd:'#e04550',or:'#e09030',c2:'#f7f8fa',tbg:'#1a1e2a',bg2:'#e8eaef'},
  {name:'ocean',label:'海洋',bg:'#eef4f8',card:'#fff',ac:'#0b7ea0',gr:'#0d9460',tx:'#152430',bd:'#c8dae6',mu:'#658599',rd:'#d9434a',or:'#d48520',c2:'#f4f8fb',tbg:'#0d2838',bg2:'#e2ecf2'},
  {name:'forest',label:'森林',bg:'#edf5ee',card:'#fff',ac:'#2d7d46',gr:'#3b9d5e',tx:'#1a2a1e',bd:'#c8dcca',mu:'#6b8d70',rd:'#c74540',or:'#c88628',c2:'#f4f8f3',tbg:'#132418',bg2:'#e0efe2'},
  {name:'sunset',label:'日落',bg:'#fdf6f0',card:'#fff',ac:'#d46530',gr:'#5d9e40',tx:'#2d1e16',bd:'#e8d5c6',mu:'#978070',rd:'#c9453d',or:'#d48028',c2:'#faf4ee',tbg:'#2a1a14',bg2:'#f6ece4'},
  {name:'purple',label:'紫韵',bg:'#f5f2fa',card:'#fff',ac:'#7648c4',gr:'#3b9460',tx:'#1e1930',bd:'#dcd4ee',mu:'#8a7ea8',rd:'#d04450',or:'#d48228',c2:'#f8f5fc',tbg:'#1a1430',bg2:'#ede8f4'},
  {name:'midnight',label:'深蓝',bg:'#0a1020',card:'#111a30',ac:'#4d8cf0',gr:'#2ea860',tx:'#c8d8f0',bd:'#1e3050',mu:'#5870a0',rd:'#e05060',or:'#e89830',c2:'#162238',tbg:'#060c18',bg2:'#0c1428'},
  {name:'mono',label:'黑白',bg:'#f8f8f8',card:'#fff',ac:'#333',gr:'#555',tx:'#111',bd:'#ddd',mu:'#999',rd:'#c33',or:'#c83',c2:'#f4f4f4',tbg:'#222',bg2:'#eee'},
]

function setTheme(name) { theme.value = name; localStorage.setItem('mftheme',name); showThemes.value = false }
function applyTheme(t) {
  const r = document.documentElement
  r.style.setProperty('--bg',t.bg); r.style.setProperty('--bg2',t.bg2)
  r.style.setProperty('--c1',t.card); r.style.setProperty('--c2',t.c2)
  r.style.setProperty('--bd',t.bd); r.style.setProperty('--tx',t.tx); r.style.setProperty('--mu',t.mu)
  r.style.setProperty('--ac',t.ac); r.style.setProperty('--gr',t.gr)
  r.style.setProperty('--rd',t.rd); r.style.setProperty('--or',t.or); r.style.setProperty('--tbg',t.tbg)
}
watch(theme, n => { const t = themes.find(x=>x.name===n); if(t) applyTheme(t) }, {immediate:true})
onMounted(() => {
  applyTheme(themes.find(x=>x.name===theme.value)||themes[0])
  document.addEventListener('click', e => { if(!e.target.closest('.theme-btn') && !e.target.closest('.theme-panel')) showThemes.value=false })
})

// Project / Plugin state
const projs=ref([]), ap=ref(null), taskMap=ref({}), plugins=ref([])
const ac=ref(''), sp=ref(null), pv=ref({}), running=ref(false)
const selTask=ref(null), res=ref(''), er=ref(''), ofs=ref([]), tab=ref('t')
const tr=ref(null), search=ref(''), copied=ref(false)
const fp=ref(''), drg=ref(false), busy=ref(false), err=ref(''), fin=ref(null), online=ref(false)

// Upload state
const uploading=ref(false), upPct=ref(0), upLabel=ref('')
const CHUNK_SIZE = 5 * 1024 * 1024 // 5MB

// --- Computed ---
const cats = computed(() => [...new Set(plugins.value.map(p=>p.category))])
const fps = computed(() => plugins.value.filter(p=>p.category===ac.value))

// --- Utils ---
function sn(s) { const a=(s||'').split('.'); return a[a.length-1] }
function fs(b) { return b>1e9?(b/1e9).toFixed(1)+' GB':b>1e6?(b/1e6).toFixed(1)+' MB':(b/1024).toFixed(1)+' KB' }
function ft(s) { return s?.replace('T',' ').slice(0,16)||'' }
function highlit(text) {
  if (!text || !search.value) return text
  const esc = search.value.replace(/[.*+?^${}()|[\]\\]/g,'\\$&')
  const parts = text.split(new RegExp(`(${esc})`,'gi'))
  return parts.map(p => ({text:p, match: p.toLowerCase()===search.value.toLowerCase()}))
}

// --- API calls ---
onMounted(async () => {
  try { const r = await axios.get('/api/settings'); cf.value = {...cf.value, ...r.data}; online.value = true }
  catch(e) { online.value = false }
  setInterval(() => { axios.get('/api/settings',{timeout:2e3}).then(()=>online.value=true).catch(()=>online.value=false) }, 1e4)
})
async function fp2() { try { const {data} = await axios.get('/api/plugins?tool='+tool.value); plugins.value = data||[] } catch(e) {} }
onMounted(fp2); watch(tool, fp2)
async function fp3() { try { const {data} = await axios.get('/api/projects'); projs.value = data.projects||[] } catch(e) {} }
onMounted(fp3)

// --- Chunked Upload ---
async function uploadFile(file) {
  err.value = ''
  busy.value = true
  uploading.value = true
  upPct.value = 0
  upLabel.value = '初始化...'

  try {
    const totalChunks = Math.ceil(file.size / CHUNK_SIZE)
    // Init
    const initRes = await axios.post('/api/upload/init', {
      filename: file.name,
      file_size: file.size,
      total_chunks: totalChunks,
      chunk_size: CHUNK_SIZE
    })
    const uploadId = initRes.data.upload_id

    // Upload chunks
    for (let i = 0; i < totalChunks; i++) {
      const start = i * CHUNK_SIZE
      const end = Math.min(start + CHUNK_SIZE, file.size)
      const chunk = file.slice(start, end)
      const fd = new FormData()
      fd.append('chunk', chunk)

      await axios.post(`/api/upload/chunk?upload_id=${uploadId}&chunk_index=${i}`, fd, { timeout: 300000 })
      upPct.value = Math.round(((i + 1) / totalChunks) * 100)
      upLabel.value = `${fs((i+1)*CHUNK_SIZE)} / ${fs(file.size)}`
    }

    // Complete
    upLabel.value = '组装中...'
    const completeRes = await axios.post('/api/upload/complete', { upload_id: uploadId })
    await fp3()
    err.value = ''
    uploading.value = false
    return completeRes.data.project
  } catch(e) {
    err.value = e.response?.data?.error || '上传失败: ' + (e.message||'网络错误')
    uploading.value = false
    throw e
  } finally {
    busy.value = false
  }
}

// --- Event handlers ---
function onPickFile(e) { const f = e.target.files?.[0]; if(f) uploadFile(f).catch(()=>{}) }
function onDrop(e) { drg.value = false; const f = e.dataTransfer.files?.[0]; if(f) uploadFile(f).catch(()=>{}) }
async function addPath() {
  const p = fp.value.trim(); if(!p) return
  err.value=''; busy.value=true
  try { const fd = new FormData(); fd.append('file_path',p); await axios.post('/api/projects',fd); fp.value=''; await fp3() }
  catch(e) { err.value=e.response?.data?.error||e.message }
  finally { busy.value=false }
}
async function open(p) {
  ap.value=p; taskMap.value={}; selTask.value=null; res.value=''; er.value=''; ofs.value=[]
  try { const {data} = await axios.get('/api/projects/'+p.id); for(const t of data.tasks||[]) { taskMap.value[t.plugin]=t } } catch(e) {}
}
async function del(p) { await axios.delete('/api/projects/'+p.id); if(ap.value?.id===p.id) { ap.value=null; taskMap.value={} }; await fp3() }
async function saveCf() { await axios.post('/api/settings',cf.value) }
function selPlugin(p) {
  sp.value=p; pv.value={}
  p.parameters?.forEach(pm=>{ let v=''; if(pm.type==='bool') v=false; else if(pm.type==='select') v=(pm.options&&pm.options[0])||''; pv.value[pm.name]=v })
  const ct = taskMap.value[p.name]
  if(ct) { selTask.value=ct; res.value=ct.result||''; er.value=ct.error_msg||''; tab.value='t'
    axios.get('/api/task/'+ct.id+'/files').then(r=>{ ofs.value=r.data.files||[]; if(ofs.value.length) tab.value='f' }).catch(()=>ofs.value=[]) }
  else { selTask.value=null; res.value=''; er.value=''; ofs.value=[] }
}
async function exec() {
  if(!ap.value||!sp.value) return
  running.value=true; er.value=''; res.value=''; ofs.value=[]; tab.value='t'; search.value=''
  try {
    const {data} = await axios.post('/api/execute',{project_id:ap.value.id,tool:tool.value,plugin:sp.value.name,parameters:pv.value,advanced:{}})
    const t = data.task; taskMap.value[sp.value.name]=t; selTask.value=t
    res.value=t.result||''; er.value=t.error_msg||''; ofs.value=data.output_files||[]
    if(ofs.value.length) tab.value='f'
    nextTick(()=>{ if(tr.value) tr.value.scrollTop=tr.value.scrollHeight })
  } catch(e) { er.value=e.response?.data?.error||e.message }
  finally { running.value=false }
}
function copyResult() {
  const text = res.value||er.value; if(!text) return
  navigator.clipboard.writeText(text).then(()=>{ copied.value=true; setTimeout(()=>copied.value=false,1500) }).catch(()=>{})
}
</script>

<style>
@import url('https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&family=JetBrains+Mono:wght@400;500;600&display=swap');

*{margin:0;padding:0;box-sizing:border-box}
:root {
  --bg:#0c0f16;--bg2:#111520;--c1:#151922;--c2:#1c2030;--bd:#272d3a;--tx:#dde1ec;
  --mu:#6e7690;--ac:#6093e6;--ac2:#4d7fdb;--gr:#3fb96b;--rd:#e65555;--or:#e6a033;--tbg:#090c12;
}

body {
  background:var(--bg);color:var(--tx);
  font:14px/1.5 'Inter',-apple-system,BlinkMacSystemFont,sans-serif;
  -webkit-font-smoothing:antialiased;overflow:hidden;
}

/* ---- Layout ---- */
.app{height:100vh;display:flex;flex-direction:column}
.topbar{height:48px;background:var(--c1);border-bottom:1px solid var(--bd);display:flex;align-items:center;justify-content:space-between;padding:0 16px;flex-shrink:0;z-index:20}
.top-left{display:flex;align-items:center;gap:8px}
.logo-icon{color:var(--ac)}
.logo-text{font-size:15px;font-weight:700;color:var(--tx);letter-spacing:-.3px}
.top-right{display:flex;align-items:center;gap:10px}
.theme-btn{background:none;border:1px solid var(--bd);border-radius:8px;padding:5px 8px;cursor:pointer;color:var(--mu);display:flex;align-items:center;justify-content:center;transition:all .15s}
.theme-btn:hover{color:var(--ac);border-color:var(--ac);background:rgba(96,147,230,.06)}
.conn-status{display:flex;align-items:center;gap:6px;padding:4px 10px;border-radius:20px;background:var(--c2);border:1px solid var(--bd);font-size:11px;color:var(--mu)}
.cs-dot{width:6px;height:6px;border-radius:50%;background:var(--rd)}
.conn-status.on .cs-dot{background:var(--gr);box-shadow:0 0 6px rgba(63,185,107,.4)}
.cs-label{font-weight:600}

/* ---- Theme Panel ---- */
.theme-panel{position:fixed;inset:0;background:rgba(0,0,0,.4);z-index:100;display:flex;align-items:center;justify-content:center;backdrop-filter:blur(4px)}
.theme-panel-inner{background:var(--c1);border:1px solid var(--bd);border-radius:12px;padding:20px;max-width:480px;width:90%;box-shadow:0 20px 60px rgba(0,0,0,.3)}
.theme-title{font-size:14px;font-weight:700;margin-bottom:14px;color:var(--tx)}
.theme-grid{display:grid;grid-template-columns:repeat(4,1fr);gap:8px}
.theme-card{display:flex;flex-direction:column;align-items:center;gap:6px;padding:12px 8px;border-radius:10px;cursor:pointer;border:2px solid transparent;position:relative;transition:all .15s}
.theme-card:hover{border-color:var(--ac);transform:translateY(-2px)}
.theme-card.sel{border-color:var(--ac);box-shadow:0 0 0 3px rgba(96,147,230,.15)}
.tc-preview{display:flex;gap:4px}
.tcp-dot{width:10px;height:10px;border-radius:50%}
.tc-name{font-size:11px;font-weight:600}
.tc-check{position:absolute;top:4px;right:6px;font-size:11px;color:var(--ac);font-weight:700}

/* ---- Sidebar ---- */
.main-layout{display:flex;flex:1;min-height:0}
.sidebar{width:272px;background:var(--c1);border-right:1px solid var(--bd);display:flex;flex-direction:column;padding:10px;gap:8px;overflow-y:auto;flex-shrink:0}
.side-section{display:flex;flex-direction:column}
.side-section.grow{flex:1;min-height:0}
.section-label{font-size:10px;font-weight:700;text-transform:uppercase;color:var(--mu);letter-spacing:.8px;margin-bottom:6px;cursor:default;user-select:none}
details.settings-section .section-label{cursor:pointer;list-style:none}
details.settings-section .section-label::-webkit-details-marker{display:none}

.path-row{display:flex;gap:6px;margin-bottom:8px}
.inp{flex:1;padding:7px 11px;background:var(--c2);border:1px solid var(--bd);border-radius:7px;color:var(--tx);font:12.5px 'JetBrains Mono',monospace;transition:border .15s}
.inp:focus{outline:none;border-color:var(--ac);box-shadow:0 0 0 3px rgba(96,147,230,.1)}
.inp::placeholder{color:var(--mu);opacity:.6}

/* Dropzone */
.dropzone{border:2px dashed var(--bd);border-radius:10px;padding:16px;text-align:center;cursor:pointer;color:var(--mu);font-size:12px;transition:all .2s;display:flex;align-items:center;justify-content:center;gap:8px;min-height:52px}
.dropzone:hover{border-color:var(--ac);color:var(--ac);background:rgba(96,147,230,.04)}
.dropzone.dragover{border-color:var(--ac);background:rgba(96,147,230,.08);color:var(--ac)}
.dropzone.uploading{cursor:default;border-style:solid;border-color:var(--bd);background:var(--c2);padding:10px 14px}

/* Upload progress */
.up-progress{width:100%;display:flex;flex-direction:column;gap:4px}
.up-bar-track{width:100%;height:6px;background:var(--bd);border-radius:3px;overflow:hidden}
.up-bar-fill{height:100%;background:var(--ac);border-radius:3px;transition:width .3s ease}
.up-text{font-size:11px;color:var(--tx);font-weight:500}

.error-msg{font-size:11px;color:var(--rd);margin-top:5px;padding:6px 10px;background:rgba(230,85,85,.08);border-radius:6px;border:1px solid rgba(230,85,85,.15)}

/* Project list */
.project-list{flex:1;overflow-y:auto;display:flex;flex-direction:column;gap:3px}
.project-card{padding:10px 12px;border-radius:8px;cursor:pointer;border:1px solid var(--bd);background:var(--c2);transition:all .12s}
.project-card:hover{background:var(--c1);border-color:var(--mu)}
.project-card.sel{border-color:var(--ac);background:rgba(96,147,230,.06);box-shadow:0 0 0 1px rgba(96,147,230,.2)}
.pc-top{display:flex;justify-content:space-between;align-items:center;gap:6px}
.pc-name{font-size:12.5px;font-weight:600;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;flex:1}
.pc-del{background:none;border:none;color:var(--mu);cursor:pointer;font-size:13px;padding:2px 6px;border-radius:5px;flex-shrink:0;transition:all .1s}
.pc-del:hover{color:#fff;background:var(--rd)}
.pc-meta{font-size:10.5px;color:var(--mu);margin-top:3px}
.empty-hint{text-align:center;padding:20px 10px;color:var(--mu);font-size:12px}
.eh-icon{font-size:28px;margin-bottom:6px}
.eh-sub{font-size:10px;margin-top:2px;opacity:.7}

/* Settings */
.settings-form{display:flex;flex-direction:column;gap:7px;padding-top:4px}
.sf-label{font-size:10px;color:var(--mu);text-transform:uppercase;font-weight:600;letter-spacing:.3px}
.sf-inp{display:block;width:100%;margin-top:3px;padding:6px 9px;background:var(--c2);border:1px solid var(--bd);border-radius:6px;color:var(--tx);font:11px 'JetBrains Mono',monospace}
.sf-inp:focus{outline:none;border-color:var(--ac)}

/* Buttons */
.btn-primary{background:var(--ac);border:none;border-radius:7px;color:#fff;cursor:pointer;font-weight:600;font-family:inherit;transition:all .15s}
.btn-primary:hover{filter:brightness(1.1);transform:translateY(-1px)}
.btn-primary:disabled{opacity:.3;cursor:not-allowed;transform:none;filter:none}
.btn-primary.sm{min-width:34px;height:34px;font-size:18px;display:flex;align-items:center;justify-content:center}
.btn-primary.s{padding:8px 14px;font-size:12px;width:100%}

.spinner{width:18px;height:18px;border:2px solid var(--bd);border-top-color:var(--ac);border-radius:50%;animation:spin .7s linear infinite;display:inline-block;flex-shrink:0}
.spinner-sm{width:14px;height:14px;border:2px solid rgba(255,255,255,.3);border-top-color:#fff;border-radius:50%;animation:spin .7s linear infinite;display:inline-block}
@keyframes spin{to{transform:rotate(360deg)}}

/* ---- Content ---- */
.content{flex:1;display:flex;flex-direction:column;padding:10px 14px;gap:6px;overflow:hidden;min-width:0}
.content.empty{align-items:center;justify-content:center;gap:16px;text-align:center}
.empty-icon{font-size:56px;line-height:1}
.empty-title{font-size:22px;font-weight:700;letter-spacing:-.3px}
.empty-desc{font-size:13px;color:var(--mu)}
.feature-tags{display:flex;gap:8px;flex-wrap:wrap;justify-content:center;margin-top:4px}
.ftag{font-size:11px;color:var(--mu);background:var(--c1);border:1px solid var(--bd);padding:5px 14px;border-radius:20px;font-weight:500}

/* Toolbar */
.toolbar{display:flex;align-items:center;justify-content:space-between;gap:12px}
.tool-tabs{display:flex;background:var(--c2);border:1px solid var(--bd);border-radius:8px;padding:2px}
.tool-tabs button{padding:5px 20px;border:none;background:none;color:var(--mu);font-size:12px;font-weight:600;cursor:pointer;border-radius:6px;font-family:inherit;transition:all .15s}
.tool-tabs button.on{background:var(--ac);color:#fff;box-shadow:0 1px 3px rgba(0,0,0,.15)}
.tb-file{font-size:11px;color:var(--mu);max-width:300px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;font-family:'JetBrains Mono',monospace}

/* Workspace */
.workspace{display:flex;gap:8px;flex:1;min-height:0}
.panel{background:var(--c1);border:1px solid var(--bd);border-radius:10px;padding:10px 12px;display:flex;flex-direction:column;overflow:hidden}
.panel-left{width:336px;min-width:336px;height:100%}
.panel-right{flex:1;min-width:0;height:100%}
.panel-label{font-size:10px;font-weight:700;text-transform:uppercase;color:var(--mu);letter-spacing:.6px;margin-bottom:6px}
.panel-header{display:flex;justify-content:flex-end;align-items:center;margin-bottom:4px;gap:8px}
.ph-actions{display:flex;align-items:center;gap:4px}
.ph-tabs{display:flex;gap:3px}

/* Category tabs */
.category-tabs{display:flex;gap:2px;flex-wrap:wrap;margin-bottom:5px}
.category-tabs button{padding:3px 9px;border:1px solid transparent;background:none;color:var(--mu);font-size:10.5px;cursor:pointer;border-radius:5px;font-family:inherit;font-weight:500;white-space:nowrap;transition:all .12s}
.category-tabs button:hover{color:var(--tx);background:var(--c2)}
.category-tabs button.on{color:var(--ac);background:rgba(96,147,230,.08);border-color:rgba(96,147,230,.2);font-weight:600}

/* Plugin grid */
.plugin-grid{display:grid;grid-template-columns:1fr 1fr;gap:3px;overflow-y:auto;flex:1;align-content:start;padding-right:2px}
.plugin-card{padding:7px 9px;border:1px solid var(--bd);border-radius:7px;cursor:pointer;background:var(--c2);display:flex;flex-direction:column;gap:2px;transition:all .12s;position:relative}
.plugin-card:hover{border-color:var(--ac);background:rgba(96,147,230,.04)}
.plugin-card.sel{border-color:var(--ac);background:rgba(96,147,230,.08);box-shadow:0 0 0 1px rgba(96,147,230,.15)}
.plugin-card.done{border-left:3px solid var(--gr)}
.plugin-card.error{border-left:3px solid var(--rd)}
.pl-top{display:flex;align-items:center;gap:5px}
.pl-name{font:12px 'JetBrains Mono',monospace;font-weight:600;color:var(--tx)}
.pl-status{width:6px;height:6px;border-radius:50%;flex-shrink:0}
.pl-status.done{background:var(--gr)}
.pl-status.error{background:var(--rd)}
.pl-desc{font-size:10px;color:var(--mu);line-height:1.3}
.pl-tags{display:flex;gap:3px;margin-top:1px}
.pl-tag{font-size:8px;padding:1px 5px;border-radius:4px;font-weight:700;text-transform:uppercase;letter-spacing:.2px}
.pl-tag.os{background:rgba(96,147,230,.12);color:var(--ac)}
.pl-tag.dump{background:rgba(230,160,51,.12);color:var(--or)}

/* Params */
.params-box{background:var(--c2);border:1px solid var(--bd);border-radius:8px;padding:8px 10px;margin-top:6px}
.param-row{display:flex;align-items:center;justify-content:space-between;font-size:11px;color:var(--mu);margin-bottom:5px}
.prm-label{flex:1;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;margin-right:6px}
.field-sm{width:110px;padding:4px 7px;background:var(--c1);border:1px solid var(--bd);border-radius:5px;color:var(--tx);font:11px 'JetBrains Mono',monospace}
.field-sm:focus{outline:none;border-color:var(--ac)}

/* Run button */
.btn-run{width:100%;margin-top:8px;padding:10px;background:var(--ac);border:none;border-radius:8px;color:#fff;font-weight:600;font-size:13px;cursor:pointer;font-family:inherit;display:flex;align-items:center;justify-content:center;gap:6px;transition:all .15s}
.btn-run:hover:not(:disabled){filter:brightness(1.1);transform:translateY(-1px)}
.btn-run:disabled{opacity:.4;cursor:not-allowed;transform:none;filter:none}

/* Terminal */
.terminal{flex:1;background:var(--tbg);border-radius:8px;padding:12px 14px;font:12.5px/1.65 'JetBrains Mono',monospace;color:#c0cce0;overflow:auto;min-height:0}
.term-status{display:flex;align-items:center;gap:8px;color:var(--ac);font-family:'Inter',sans-serif}
.term-placeholder{display:flex;flex-direction:column;align-items:center;justify-content:center;height:100%;color:var(--mu);font-family:'Inter',sans-serif;gap:8px}
.tp-icon{font-size:28px;opacity:.5}
.tp-hint{font-size:10px;background:rgba(96,147,230,.08);padding:4px 12px;border-radius:20px;color:var(--ac)}
.term-error{color:var(--rd);white-space:pre-wrap;word-break:break-all}
.term-output{white-space:pre-wrap;word-break:break-all}
.hl{background:#fbbf24;color:#000;border-radius:2px;padding:0 2px}
.search-input{padding:4px 9px;background:var(--c2);border:1px solid var(--bd);border-radius:6px;color:var(--tx);font:11px 'JetBrains Mono',monospace;width:120px}
.search-input:focus{outline:none;border-color:var(--ac)}
.action-btn{background:var(--c2);border:1px solid var(--bd);border-radius:6px;color:var(--mu);cursor:pointer;padding:4px 9px;font-size:10.5px;font-family:inherit;font-weight:500;white-space:nowrap;transition:all .12s}
.action-btn:hover{color:var(--ac);border-color:var(--ac);background:rgba(96,147,230,.04)}
.ph-tabs button{padding:3px 10px;border:1px solid var(--bd);background:var(--c2);color:var(--mu);font-size:10px;cursor:pointer;border-radius:5px;font-family:inherit;font-weight:500;transition:all .12s}
.ph-tabs button.on{border-color:var(--ac);color:var(--ac);background:rgba(96,147,230,.08)}

/* File list */
.file-list{flex:1;overflow-y:auto}
.file-row{display:flex;align-items:center;gap:10px;padding:8px 12px;background:var(--c2);border:1px solid var(--bd);border-radius:7px;margin-bottom:3px;font-size:12px;transition:background .1s}
.file-row:hover{background:var(--c1)}
.fr-icon{font-size:16px;flex-shrink:0}
.fr-name{flex:1;font:11.5px 'JetBrains Mono',monospace;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.fr-size{color:var(--mu);font-size:10px;flex-shrink:0}
.fr-dl{padding:5px 12px;background:var(--gr);color:#fff;text-decoration:none;border-radius:6px;font-size:10.5px;font-weight:600;flex-shrink:0;transition:all .12s}
.fr-dl:hover{filter:brightness(1.15);transform:translateY(-1px)}

/* Status bar */
.status-bar{display:flex;align-items:center;gap:5px;margin-top:6px;font-size:11px;color:var(--mu);padding-top:6px;border-top:1px solid var(--bd)}
.sb-dot{width:6px;height:6px;border-radius:50%;flex-shrink:0}
.sb-dot.done{background:var(--gr)}
.sb-dot.error{background:var(--rd)}

/* Scrollbar */
::-webkit-scrollbar{width:5px}::-webkit-scrollbar-track{background:transparent}::-webkit-scrollbar-thumb{background:var(--bd);border-radius:3px}
::-webkit-scrollbar-thumb:hover{background:var(--mu)}
</style>
