const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const source = fs.readFileSync(require('node:path').join(__dirname, 'src/task-snapshots.js'), 'utf8');
function makeSync() { const ctx = vm.createContext({}); vm.runInContext(source,ctx);return new ctx.TaskSnapshots(new Map()); }

test('clear rejects delayed response and late progress; new requests still work', () => {
 const sync=makeSync(); sync.tasks.set('old',{id:'old'});
 const old=sync.request(); sync.clear();
 assert.equal(sync.apply(old,[{id:'old'}]),false);
 assert.equal(sync.progress({id:'old',status:'completed'}),false);
 assert.equal(sync.tasks.size,0);
 assert.equal(sync.apply(sync.request(),[{id:'new'}]),true);
 assert.equal(sync.tasks.size,1);
});
test('empty authoritative snapshot removes ghosts; out of order snapshots ignored',()=>{
 const sync=makeSync(); const first=sync.request(),second=sync.request();
 sync.apply(second,[{id:'new'}]); assert.equal(sync.apply(first,[{id:'old'}]),false);
 sync.apply(sync.request(),[]); assert.equal(sync.tasks.size,0);
});
test('deletion invalidates snapshots and late completion events',()=>{
 const sync=makeSync();sync.tasks.set('one',{id:'one'});const pending=sync.request();
 sync.remove('one');assert.equal(sync.apply(pending,[{id:'one'}]),false);
 assert.equal(sync.progress({id:'one'}),false);
});

function appFixture(api) {
 const handlers = {}, alerts=[];
 const button={disabled:false,addEventListener:(name,fn)=>{handlers[name]=fn}};
 const ctx=vm.createContext({
  window:{go:{main:{App:api}},alert:value=>alerts.push(value)},
  document:{getElementById:id=>id==='clear-queue-btn'?button:null,addEventListener:()=>{},querySelectorAll:()=>[]},
  localStorage:{getItem:()=>null,setItem:()=>{},removeItem:()=>{}},
  setInterval:()=>1,clearInterval:()=>{},console:{warn:()=>{}},
 });
 vm.runInContext(source,ctx);
 vm.runInContext(fs.readFileSync(require('node:path').join(__dirname,'src/app.js'),'utf8'),ctx);
 vm.runInContext('bindEvents()',ctx);
 return {ctx,button,handlers,alerts,tasks:vm.runInContext('state.tasksMap',ctx)};
}

test('actual clear button rejects a pre-clear GetAllTasks response',async()=>{
 let resolve;
 const app=appFixture({GetAllTasks:()=>new Promise(r=>resolve=r),ClearAllTasksAndCaches:async()=>{}});
 app.tasks.set('old',{id:'old',status:'paused'});
 const pending=vm.runInContext('refreshTaskSnapshot()',app.ctx);
 await app.handlers.click();
 resolve([{id:'old',status:'paused'}]);await pending;
 assert.equal(app.tasks.size,0);
 assert.equal(app.button.disabled,false);
});

test('actual clear failure retains queue and displays an error',async()=>{
 const app=appFixture({ClearAllTasksAndCaches:async()=>{throw new Error('disk denied')}});
 app.tasks.set('old',{id:'old',status:'paused'});
 await app.handlers.click();
 assert.equal(app.tasks.size,1);
 assert.equal(app.alerts.length,1);
 assert.equal(app.button.disabled,false);
});

test('clear queue protects running tasks and asks before clearing paused/queued tasks', async () => {
 const clearCalls = [];
 let confirmPrompt = null;
 let confirmAnswer = false;
 const handlers = {};
 const button = { disabled: false, addEventListener: (name, fn) => { handlers[name] = fn; } };
 const ctx = vm.createContext({
  window: {
   go: {
    main: {
     App: {
      ClearQueueTasks: async (includePending) => { clearCalls.push(includePending); },
      GetAllTasks: async () => clearCalls.at(-1)
       ? [{ id: 'run1', status: 'running' }]
       : [{ id: 'run1', status: 'running' }, { id: 'pause1', status: 'paused' }],
     },
    },
   },
   confirm: (msg) => { confirmPrompt = msg; return confirmAnswer; },
   alert: () => {},
  },
  document: { getElementById: id => id === 'clear-queue-btn' ? button : null, addEventListener: () => {}, querySelectorAll: () => [] },
  localStorage: { getItem: () => null, setItem: () => {}, removeItem: () => {} },
  setInterval: () => 1, clearInterval: () => {}, console: { warn: () => {} },
 });
 vm.runInContext(source, ctx);
 vm.runInContext(fs.readFileSync(require('node:path').join(__dirname, 'src/app.js'), 'utf8'), ctx);
 vm.runInContext('bindEvents()', ctx);
 const tasks = vm.runInContext('state.tasksMap', ctx);
 tasks.set('run1', { id: 'run1', status: 'running' });
 tasks.set('pause1', { id: 'pause1', status: 'paused' });
 tasks.set('done1', { id: 'done1', status: 'completed' });

 // 1. User cancels confirmation: nothing cleared.
 confirmAnswer = false;
 await handlers.click();
 assert.ok(confirmPrompt);
 assert.deepEqual(clearCalls, []);
 assert.equal(tasks.size, 3);

 // 2. User confirms clearing pending/paused: running task still preserved.
 confirmAnswer = true;
 await handlers.click();
 assert.deepEqual(clearCalls, [true]);
 assert.equal(tasks.has('run1'), true);
 assert.equal(tasks.has('pause1'), false);
 assert.equal(tasks.has('done1'), false);
});

test('Cloudflare F12 modal adapts to MissAV without ReferenceError and decorates stream hints',()=>{
 const makeEl = (hidden=false) => {
  const classes = new Set(hidden ? ['hidden'] : []);
  return {
   value: '',
   textContent: '',
   classList: {
    add: (...c) => c.forEach(x => classes.add(x)),
    remove: (...c) => c.forEach(x => classes.delete(x)),
    contains: c => classes.has(c),
   },
   addEventListener: () => {},
  };
 };
 const els = {
  'supjav-tutorial-modal': makeEl(true),
  'supjav-modal-title': makeEl(),
  'supjav-modal-subtitle': makeEl(),
  'supjav-modal-banner': makeEl(),
  'supjav-direct-stream-input': makeEl(),
  'supjav-clipboard-status': makeEl(true),
 };
 const ctx = vm.createContext({
  URL,
  encodeURIComponent,
  window: {},
  navigator: { language: 'zh-CN' },
  document: {
   documentElement: { lang: 'zh-CN' },
   getElementById: id => els[id] || null,
   addEventListener: () => {},
   querySelectorAll: () => [],
   querySelector: () => null,
  },
  localStorage: { getItem: () => null, setItem: () => {}, removeItem: () => {} },
  setInterval: () => 1,
  clearInterval: () => {},
  console: { warn: () => {} },
 });
 ctx.window = ctx;
 vm.runInContext(fs.readFileSync(require('node:path').join(__dirname, 'src/i18n.js'), 'utf8'), ctx);
 vm.runInContext(source, ctx);
 vm.runInContext(fs.readFileSync(require('node:path').join(__dirname, 'src/app.js'), 'utf8'), ctx);

 vm.runInContext('openSupJavTutorialModal("https://missav.live/en/fc2-ppv-4989361")', ctx);
 assert.equal(els['supjav-tutorial-modal'].classList.contains('hidden'), false);
 assert.match(els['supjav-modal-title'].textContent, /MissAV/);
 assert.doesNotMatch(els['supjav-modal-title'].textContent, /SupJav/);
 assert.match(els['supjav-modal-banner'].textContent, /MissAV/);

 const decorated = vm.runInContext('decorateSupJavStreamUrl("https://cdn.example.com/master.m3u8")', ctx);
 assert.match(decorated, /omni_referer=https%3A%2F%2Fmissav\.live%2Fen%2Ffc2-ppv-4989361/);
 assert.match(decorated, /omni_title=MissAV_fc2-ppv-4989361/);

 // cURL-extracted link already carries accurate omni_referer/omni_origin from redirected mirror;
 // decorateSupJavStreamUrl must preserve it while still appending omni_title.
 const curlLink = 'https://surrit.com/u/720p/video.m3u8#omni_referer=https%3A%2F%2Fmissav.ws%2F&omni_origin=https%3A%2F%2Fmissav.ws';
 const decoratedCurl = vm.runInContext(`decorateSupJavStreamUrl(${JSON.stringify(curlLink)})`, ctx);
 assert.match(decoratedCurl, /omni_referer=https%3A%2F%2Fmissav\.ws%2F/);
 assert.match(decoratedCurl, /omni_origin=https%3A%2F%2Fmissav\.ws/);
 assert.match(decoratedCurl, /omni_title=MissAV_fc2-ppv-4989361/);

 vm.runInContext('openSupJavTutorialModal("https://supjav.com/12345.html")', ctx);
 assert.match(els['supjav-modal-title'].textContent, /SupJav/);

 vm.runInContext('openSupJavTutorialModal("https://movies.example.com/watch/ep1", "generic")', ctx);
 assert.match(els['supjav-modal-title'].textContent, /movies\.example\.com/);
 assert.match(els['supjav-modal-title'].textContent, /自动抓流/);
});

test('analyzeSingleVideo guards against re-entrancy and restores localized button label', async () => {
 let analyzeCalls = 0;
 let finishAnalyze;
 const urlEl = { value: 'https://www.youtube.com/watch?v=test123', addEventListener: () => {} };
 const btnEl = { disabled: false, textContent: '解析画质', addEventListener: () => {} };
 const resCardEl = { classList: { add: () => {}, remove: () => {} } };
 const stubEl = () => ({ textContent: '', src: '', innerHTML: '', classList: { add: () => {}, remove: () => {} }, addEventListener: () => {} });
 const els = {
  'url-input': urlEl,
  'analyze-submit-btn': btnEl,
  'resolution-selector-card': resCardEl,
  'res-video-title': stubEl(),
  'res-video-thumb': stubEl(),
  'res-video-meta': stubEl(),
  'res-chips-container': stubEl(),
 };
 const ctx = vm.createContext({
  URL,
  window: {},
  navigator: { language: 'zh-CN' },
  document: {
   documentElement: { lang: 'zh-CN' },
   getElementById: id => els[id] || null,
   addEventListener: () => {},
   querySelectorAll: () => [],
   querySelector: () => null,
  },
  localStorage: { getItem: () => null, setItem: () => {}, removeItem: () => {} },
  setInterval: () => 1,
  clearInterval: () => {},
  console: { warn: () => {} },
 });
 ctx.window = ctx;
 ctx.go = {
  main: {
   App: {
    AnalyzeVideo: () => {
     analyzeCalls++;
     return new Promise(r => { finishAnalyze = r; });
    },
   },
  },
 };
 vm.runInContext(fs.readFileSync(require('node:path').join(__dirname, 'src/i18n.js'), 'utf8'), ctx);
 vm.runInContext(source, ctx);
 vm.runInContext(fs.readFileSync(require('node:path').join(__dirname, 'src/app.js'), 'utf8'), ctx);

 const p1 = vm.runInContext('analyzeSingleVideo()', ctx);
 const p2 = vm.runInContext('analyzeSingleVideo()', ctx);
 assert.equal(analyzeCalls, 1);
 assert.equal(btnEl.disabled, true);
 finishAnalyze({ title: 'Demo', duration: '01:00', platform: 'youtube', formats: [{ formatId: 'best', resolution: 'Best', ext: 'mp4' }] });
 await Promise.all([p1, p2]);
 assert.equal(btnEl.disabled, false);
 assert.equal(btnEl.textContent, '解析画质');
});

test('frontend-backend contract audit: HTML IDs, 4-locale i18n keys, and Go Wails bindings all match', async () => {
 const path = require('node:path');
 const repoRoot = path.resolve(__dirname, '..');
 const html = fs.readFileSync(path.join(__dirname, 'src/index.html'), 'utf8');
 const js = fs.readFileSync(path.join(__dirname, 'src/app.js'), 'utf8');
 const i18nSrc = fs.readFileSync(path.join(__dirname, 'src/i18n.js'), 'utf8');
 const goApp = fs.readFileSync(path.join(repoRoot, 'app.go'), 'utf8') + '\n' +
  fs.readFileSync(path.join(repoRoot, 'app_updater.go'), 'utf8');

 const htmlIds = new Set([...html.matchAll(/id=["']([^"']+)["']/g)].map(m => m[1]));
 const jsIds = [...js.matchAll(/getElementById\(["']([^"']+)["']\)/g)].map(m => m[1]);
 assert.deepEqual(jsIds.filter(id => !htmlIds.has(id)), []);

 const ctx = vm.createContext({
  window: {},
  navigator: { language: 'zh-CN' },
  document: { documentElement: {}, querySelectorAll: () => [], getElementById: () => null },
  localStorage: { getItem: () => null, setItem: () => {} },
 });
 ctx.window = ctx;
 vm.runInContext(i18nSrc, ctx);
 const tKeys = [...js.matchAll(/\bt\(["']([^"']+)["']/g)].map(m => m[1]);
 const htmlI18n = [...html.matchAll(/data-i18n(?:-placeholder|-title)?=["']([^"']+)["']/g)].map(m => m[1]);
 const allKeys = [...new Set([...tKeys, ...htmlI18n])];
 for (const lang of ['zh-CN', 'en', 'ja', 'zh-TW']) {
  await ctx.i18n.setLanguage(lang);
  assert.deepEqual(allKeys.filter(k => ctx.i18n.t(k) === k), [], `missing i18n keys in ${lang}`);
 }

 const goMethods = new Set([...goApp.matchAll(/func\s+\(a\s+\*App\)\s+([A-Z][A-Za-z0-9_]*)\s*\(/g)].map(m => m[1]));
 const jsApiCalls = [...new Set([...js.matchAll(/(?:App|api|appApi)\??\.([A-Z][A-Za-z0-9_]*)/g)].map(m => m[1]))];
 assert.deepEqual(jsApiCalls.filter(m => !goMethods.has(m)), []);

 const css = fs.readFileSync(path.join(__dirname, 'src/styles.css'), 'utf8');
 const buttonClasses = new Set([...html.matchAll(/\b(button-[a-z0-9-]+)\b/g)].map(m => m[1]));
 for (const cls of buttonClasses) {
  assert.ok(css.includes('.' + cls), `missing CSS definition for .${cls}`);
 }
 for (const requiredCls of ['badge', 'badge-status', 'queue-action-btn']) {
  assert.ok(new RegExp(`\\.${requiredCls}\\b`).test(css), `missing CSS definition for .${requiredCls}`);
 }
});
