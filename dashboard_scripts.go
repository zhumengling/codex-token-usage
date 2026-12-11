package main

const dashboardScripts = `
if(window.self!==window.top)document.documentElement.classList.add('embedded');
const managementApi='/v0/management/plugins/__PLUGIN_ID__/summary';
const managementExportApi='/v0/management/plugins/__PLUGIN_ID__/export';
const providerReportApi='/v0/management/plugins/__PLUGIN_ID__/provider-report';
const providerBudgetConfigApi='/v0/management/plugins/__PLUGIN_ID__/config';
const managementAutobanReleaseApi='/v0/management/plugins/__PLUGIN_ID__/autobans/release';
const managementInvalidAuthResolveApi='/v0/management/plugins/__PLUGIN_ID__/invalid-auths/resolve';
const managementXAIStateResolveApi='/v0/management/plugins/__PLUGIN_ID__/xai-states/resolve';
const managementAuthImportPreviewApi='/v0/management/plugins/__PLUGIN_ID__/auth-import/preview';
const managementAuthImportCommitApi='/v0/management/plugins/__PLUGIN_ID__/auth-import/commit';
const managementQuotaActivationPreviewApi='/v0/management/plugins/__PLUGIN_ID__/quota-activation/preview';
const managementQuotaActivationRunApi='/v0/management/plugins/__PLUGIN_ID__/quota-activation/run';
const managementClaudeQuotaApi='/v0/management/plugins/__PLUGIN_ID__/claude-quota';
const managementAuthFilesApi='/v0/management/auth-files';
const managementAuthFileStatusApi='/v0/management/auth-files/status';
const managementAuthFieldsApi='/v0/management/auth-files/fields';
const managementCodexAuthUrlApi='/v0/management/codex-auth-url';
const managementAuthStatusApi='/v0/management/get-auth-status';
const keyEl=document.getElementById('key');
const languageEl=document.getElementById('language');
const authImportModal=document.getElementById('auth-import-modal');
const authImportTextEl=document.getElementById('auth-import-text');
const authImportStatusEl=document.getElementById('auth-import-status');
const authImportResultsEl=document.getElementById('auth-import-results');
const batchProxyModal=document.getElementById('batch-proxy-modal');
const batchProxyUrlEl=document.getElementById('batch-proxy-url');
const batchProxyStatusEl=document.getElementById('batch-proxy-status');
const invalidAuthModal=document.getElementById('invalid-auth-modal');
const invalidAuthStatusEl=document.getElementById('invalid-auth-status');
const invalidAuthOAuthUrlEl=document.getElementById('invalid-auth-oauth-url');
const workspaceDeactivatedModal=document.getElementById('workspace-deactivated-modal');
const workspaceDeactivatedStatusEl=document.getElementById('workspace-deactivated-status');
const autobanReleaseModal=document.getElementById('autoban-release-modal');
const autobanReleaseStatusEl=document.getElementById('autoban-release-status');
const logExportModal=document.getElementById('log-export-modal');
const logExportStatusEl=document.getElementById('log-export-status-text');
const quotaActivationModal=document.getElementById('quota-activation-modal');
const quotaActivationStatusEl=document.getElementById('quota-activation-status');
const quotaActivationResultsEl=document.getElementById('quota-activation-results');
const cpaStoragePrefix='enc::v1::';
const cpaSecureStorageSalt='cli-proxy-api-webui::secure-storage';
let lastData=null;
let activeProviderReport=null;
let failedReportProvider='';
let providerBudgetSaving=false;
let claudeQuotaData=null;
let accountPage=1;
let accountPageSize=25;
let autobanPage=1;
let autobanPageSize=10;
let invalidAuthPage=1;
const invalidAuthPageSize=10;
let invalidAuthSelected=new Set();
let invalidAuthOAuthTimer=null;
let invalidAuthOAuthKey='';
let workspaceDeactivatedPage=1;
const workspaceDeactivatedPageSize=10;
let workspaceDeactivatedSelected=new Set();
let autobanReleasePage=1;
const autobanReleasePageSize=10;
let autobanReleaseSelected=new Set();
let invalidAuthDeleting=false;
let workspaceDeactivatedDeleting=false;
let autobanReleaseBusy=false;
let quotaActivationBusy=false;
let quotaActivationPreview=null;
let quotaActivationRun=null;
let quotaActivationPollTimer=null;
let quotaActivationSelected=new Set();
let quotaActivationPage=1;
let quotaActivationRenderedJobID='';
const quotaActivationPageSize=50;
let activePage='overview';
let currentLang=effectiveLanguage();
let loading=false;
let summaryAbortController=null;
let summaryStaleRefreshTimer=null;
const summaryWindowCache=new Map();
const rememberKeyEl=document.getElementById('remember-key');
const deviceKey='cpa_token_usage_device_key';
const rememberPreference='cpa_token_usage_remember';
let ignoreHostKey=safeStorageGet(safeLocalStorage(),'cpa_token_usage_manual_login')==='1';
rememberKeyEl.checked=safeStorageGet(safeLocalStorage(),rememberPreference)!=='0';
rememberKeyEl.onchange=()=>{
  safeStorageSet(safeLocalStorage(),rememberPreference,rememberKeyEl.checked?'1':'0');
  if(!rememberKeyEl.checked)safeStorageRemove(safeLocalStorage(),deviceKey);
  else load(false,false,{abortPrevious:true});
};
document.getElementById('forget-key').onclick=()=>{
  ignoreHostKey=true;
  safeStorageSet(safeLocalStorage(),'cpa_token_usage_manual_login','1');
  safeStorageRemove(safeLocalStorage(),deviceKey);
  safeStorageRemove(safeSessionStorage(),'cpa_token_usage_key');
  keyEl.value='';
  location.reload();
};
const saved=managementKey(); if(saved) keyEl.value=saved;
` + dashboardOverview + `
initOverview();
` + dashboardRates + `
initLanguageControl();
initAuthImportControl();
initBatchProxyControl();
initInvalidAuthControl();
initWorkspaceDeactivatedControl();
initAutobanReleaseControl();
initLogExportControl();
initQuotaActivationControl();
initUIPreferences();
applyHostTheme();
observeHostTheme();
document.getElementById('refresh').onclick=()=>load(true,false,{abortPrevious:true});
document.getElementById('window').onchange=e=>{showCachedSummaryForWindow(e.target.value);load(false,false,{keepExisting:true,abortPrevious:true})};
document.getElementById('export-logs').onclick=openLogExportModal;
const navToggle=document.getElementById('nav-toggle');
function setNavigation(open){
  document.body.classList.toggle('nav-open',open);
  navToggle.setAttribute('aria-expanded',String(open));
}
navToggle.onclick=()=>setNavigation(navToggle.getAttribute('aria-expanded')!=='true');
document.addEventListener('keydown',event=>{
  if(event.key==='Escape'&&document.body.classList.contains('nav-open')){setNavigation(false);navToggle.focus()}
});
document.querySelector('.rail-tools').addEventListener('click',()=>setNavigation(false));
keyEl.addEventListener('keydown',event=>{if(event.key==='Enter')document.getElementById('refresh').click()});
document.getElementById('tab-strip').addEventListener('click',e=>{const btn=e.target.closest('.tab[data-target]');if(btn)navigate(btn.dataset.target)});
document.getElementById('account-filter').oninput=()=>{accountPage=1;renderAccounts()};
document.getElementById('account-sort').onchange=e=>{safeStorageSet(safeLocalStorage(),'cpa_token_usage_account_sort',e.target.value);accountPage=1;renderAccounts()};
document.getElementById('account-page-size').onchange=(e)=>{accountPageSize=Number(e.target.value)||25;safeStorageSet(safeLocalStorage(),'cpa_token_usage_account_page_size',String(accountPageSize));accountPage=1;renderAccounts()};
document.getElementById('account-prev').onclick=()=>{accountPage=Math.max(1,accountPage-1);renderAccounts()};
document.getElementById('account-next').onclick=()=>{accountPage=accountPage+1;renderAccounts()};
document.getElementById('autoban-page-size').onchange=(e)=>{autobanPageSize=Number(e.target.value)||10;safeStorageSet(safeLocalStorage(),'cpa_token_usage_autoban_page_size',String(autobanPageSize));autobanPage=1;renderAutobans(poolData().autobans)};
document.getElementById('autoban-prev').onclick=()=>{autobanPage=Math.max(1,autobanPage-1);renderAutobans(poolData().autobans)};
document.getElementById('autoban-next').onclick=()=>{autobanPage=autobanPage+1;renderAutobans(poolData().autobans)};
  setInterval(()=>{if(!document.hidden&&!loading&&!invalidAuthDeleting&&!workspaceDeactivatedDeleting&&!autobanReleaseBusy&&!quotaActivationBusy)load()},15000);
function initUIPreferences(){

  const savedSort=safeStorageGet(safeLocalStorage(),'cpa_token_usage_account_sort'); if(savedSort&&selectHasValue('account-sort',savedSort))document.getElementById('account-sort').value=savedSort;
  const savedPage=Number(safeStorageGet(safeLocalStorage(),'cpa_token_usage_account_page_size')||25); if(savedPage){accountPageSize=savedPage;document.getElementById('account-page-size').value=String(savedPage)}
  const savedAutobanPage=Number(safeStorageGet(safeLocalStorage(),'cpa_token_usage_autoban_page_size')||10); if(savedAutobanPage&&selectHasValue('autoban-page-size',String(savedAutobanPage))){autobanPageSize=savedAutobanPage;document.getElementById('autoban-page-size').value=String(savedAutobanPage)}
  initAccountColumns();
}
function selectHasValue(id,value){return Array.from(document.getElementById(id).options||[]).some(o=>o.value===value)}
function accountColumnsKey(){return 'cpa_token_usage_account_columns'}
function loadAccountColumns(){try{return JSON.parse(safeStorageGet(safeLocalStorage(),accountColumnsKey())||'{}')}catch(e){return {}}}
function saveAccountColumns(values){safeStorageSet(safeLocalStorage(),accountColumnsKey(),JSON.stringify(values))}
function initAccountColumns(){
  const values=loadAccountColumns();
  document.querySelectorAll('#account-columns input[data-col]').forEach(input=>{
    if(Object.prototype.hasOwnProperty.call(values,input.dataset.col))input.checked=!!values[input.dataset.col];
    input.onchange=()=>{const next=loadAccountColumns();next[input.dataset.col]=input.checked;saveAccountColumns(next);applyAccountColumns()};
  });
  applyAccountColumns();
}
function applyAccountColumns(){
  const values=loadAccountColumns();
  document.querySelectorAll('#account-columns input[data-col]').forEach(input=>{
    const on=Object.prototype.hasOwnProperty.call(values,input.dataset.col)?!!values[input.dataset.col]:input.checked;
    input.checked=on;
    document.body.classList.toggle('hide-account-'+input.dataset.col,!on);
  });
}
function currentLogExportScope(){
  if(activePage==='codex')return {scope:'codex',provider:''};
  if(activePage==='xai')return {scope:'xai',provider:''};
  if(activePage==='claude')return {scope:'claude',provider:''};
  if(activePage==='providers')return {scope:'providers',provider:''};
  if(activePage.startsWith('provider-'))return {scope:'provider',provider:endpointName()||historicalDetail||''};
  const page=document.querySelector('.tab[data-target="'+activePage+'"]');
  return {scope:'provider',provider:page?.dataset.provider||''};
}
function initLogExportControl(){
  document.getElementById('log-export-close').onclick=closeLogExportModal;
  document.getElementById('log-export-close-bottom').onclick=closeLogExportModal;
  document.getElementById('log-export-apply').onclick=downloadLogExport;
  logExportModal.addEventListener('click',e=>{if(e.target===logExportModal)closeLogExportModal()});
  document.addEventListener('keydown',e=>{if(e.key==='Escape'&&!logExportModal.hidden)closeLogExportModal()});
}
function initQuotaActivationControl(){
  document.getElementById('quota-activation-open').onclick=openQuotaActivationModal;
  document.getElementById('quota-activation-close').onclick=closeQuotaActivationModal;
  document.getElementById('quota-activation-close-bottom').onclick=closeQuotaActivationModal;
  document.getElementById('quota-activation-preview').onclick=previewQuotaActivation;
  document.getElementById('quota-activation-run').onclick=runQuotaActivation;
  document.getElementById('quota-activation-ack').onchange=syncQuotaActivationRunButton;
  document.getElementById('quota-activation-force').onchange=()=>{
    document.getElementById('quota-activation-ack').checked=false;
    quotaActivationSelected.clear();quotaActivationPage=1;
    if(quotaActivationPreview)renderQuotaActivation(quotaActivationPreview);else syncQuotaActivationRunButton();
    if(document.getElementById('quota-activation-force').checked)setQuotaActivationStatus('强制恢复模式：请明确勾选账号后重新预览。','warn');
  };
  quotaActivationResultsEl.addEventListener('change',e=>{
    const input=e.target.closest('input[data-activation-auth]');if(!input)return;
    if(input.checked)quotaActivationSelected.add(input.dataset.activationAuth);else quotaActivationSelected.delete(input.dataset.activationAuth);
    syncQuotaActivationRunButton();
  });
  document.getElementById('quota-activation-prev').onclick=()=>{quotaActivationPage=Math.max(1,quotaActivationPage-1);if(quotaActivationRun||quotaActivationPreview)renderQuotaActivation(quotaActivationRun||quotaActivationPreview)};
  document.getElementById('quota-activation-next').onclick=()=>{quotaActivationPage++;if(quotaActivationRun||quotaActivationPreview)renderQuotaActivation(quotaActivationRun||quotaActivationPreview)};
  quotaActivationModal.addEventListener('click',e=>{if(e.target===quotaActivationModal)closeQuotaActivationModal()});
  document.addEventListener('keydown',e=>{if(e.key==='Escape'&&!quotaActivationModal.hidden)closeQuotaActivationModal()});
}
function openQuotaActivationModal(){
  quotaActivationModal.hidden=false;
  if(!quotaActivationPreview&&!quotaActivationRun)setQuotaActivationStatus('等待预览新鲜账号。','');
  setTimeout(()=>document.getElementById('quota-activation-preview').focus(),0);
}
function closeQuotaActivationModal(){
  if(quotaActivationBusy)return;
  quotaActivationModal.hidden=true;
  if(quotaActivationPollTimer){clearTimeout(quotaActivationPollTimer);quotaActivationPollTimer=null}
}
function setQuotaActivationStatus(text,tone){
  quotaActivationStatusEl.classList.remove('ok','warn','bad');if(tone)quotaActivationStatusEl.classList.add(tone);quotaActivationStatusEl.textContent=tr(text);
}
function quotaActivationHeaders(){
  const key=managementKey();
  if(!key){showFallbackKeyInput();setQuotaActivationStatus('请在页面顶部填写 CPA 管理密钥后重试。','warn');return null}
  safeStorageSet(safeSessionStorage(),'cpa_token_usage_key',key);
  return {Authorization:'Bearer '+key,'Content-Type':'application/json',Accept:'application/json'};
}
function selectedQuotaActivationIndexes(){
  return Array.from(quotaActivationSelected).filter(Boolean);
}
async function quotaActivationJSON(url,options={}){
  const headers=quotaActivationHeaders();if(!headers)throw new Error('management_key_required');
  const res=await fetch(url,Object.assign({},options,{headers:Object.assign({},headers,options.headers||{})}));
  let body={};try{body=await res.json()}catch(e){}
  if(res.status===401)rejectManagementKey(headers.Authorization.slice(7));
  if(!res.ok)throw new Error(body.message||body.error||('HTTP '+res.status));
  return body;
}
async function previewQuotaActivation(){
  if(quotaActivationBusy)return;
  const force=document.getElementById('quota-activation-force').checked;
  const selected=selectedQuotaActivationIndexes();
  const forceDiscovery=force&&!selected.length&&!quotaActivationPreview;
  if(force&&!selected.length&&!forceDiscovery){setQuotaActivationStatus('强制恢复模式必须先明确勾选账号。','warn');return}
  quotaActivationBusy=true;quotaActivationPreview=null;quotaActivationRun=null;
  document.getElementById('quota-activation-ack').checked=false;
  syncQuotaActivationControls();
  setQuotaActivationStatus(forceDiscovery?'正在读取账号；完成后请明确选择强制恢复账号。':(force?'正在预览选中的强制恢复账号...':'正在读取额度并预览新鲜账号...'),'');
  try{
    const started=await quotaActivationJSON(managementQuotaActivationPreviewApi,{method:'POST',body:JSON.stringify({force:force&&!forceDiscovery,auth_indexes:force&&!forceDiscovery?selected:[]})});
    await pollQuotaActivation(started.poll_url,'preview');
  }catch(e){quotaActivationBusy=false;setQuotaActivationStatus('额度启动预览失败：'+e.message,'bad');syncQuotaActivationControls()}
}
async function pollQuotaActivation(url,kind){
  try{
    const job=await quotaActivationJSON(url);
    if(kind==='preview'){quotaActivationPreview=job;renderQuotaActivation(job)}else{quotaActivationRun=job;renderQuotaActivation(job)}
    if(job.state==='queued'||job.state==='running'){
      setQuotaActivationStatus((kind==='preview'?'预览中：':'执行中：')+Number(job.completed_accounts||0)+' / '+Number(job.total_accounts||0),'');
      quotaActivationPollTimer=setTimeout(()=>pollQuotaActivation(url,kind),500);
      return;
    }
    quotaActivationBusy=false;syncQuotaActivationControls();
    if(job.state==='completed'){
      const forceDiscovery=kind==='preview'&&document.getElementById('quota-activation-force').checked&&!job.force;
      setQuotaActivationStatus(forceDiscovery?'账号清单已载入；请明确勾选账号后再次预览强制模式。':(kind==='preview'?'预览完成，请核对并确认选中账号。':'一次性执行完成，请核对每个账号的验证结果。'),forceDiscovery?'warn':(kind==='preview'?'ok':(job.failed_accounts?'warn':'ok')));
    }else setQuotaActivationStatus((kind==='preview'?'预览失败：':'执行失败：')+(job.error||job.state),'bad');
  }catch(e){quotaActivationBusy=false;setQuotaActivationStatus((kind==='preview'?'额度启动预览失败：':'额度启动执行失败：')+e.message,'bad');syncQuotaActivationControls()}
}
function renderQuotaActivation(job){
  const isRun=job.type==='run';
  const rows=job.accounts||[];
  const forceDiscovery=!isRun&&document.getElementById('quota-activation-force').checked&&!job.force;
  if(quotaActivationRenderedJobID!==job.id){
    quotaActivationRenderedJobID=job.id;quotaActivationPage=1;quotaActivationSelected.clear();
  }
  if(quotaActivationBusy&&!isRun&&!forceDiscovery&&(job.state==='queued'||job.state==='running'||job.state==='completed')){
    rows.filter(row=>row.eligible).forEach(row=>quotaActivationSelected.add(row.auth_index));
  }
  const pageCount=Math.max(1,Math.ceil(rows.length/quotaActivationPageSize));
  quotaActivationPage=Math.min(Math.max(1,quotaActivationPage),pageCount);
  const pageRows=rows.slice((quotaActivationPage-1)*quotaActivationPageSize,quotaActivationPage*quotaActivationPageSize);
  document.getElementById('quota-activation-summary').textContent=(isRun?'执行':'预览')+' '+Number(job.completed_accounts||0)+' / '+Number(job.total_accounts||0)+' · 可执行 '+Number(job.eligible_accounts||0)+' · 跳过 '+Number(job.skipped_accounts||0)+' · 未知 '+Number(job.unknown_accounts||0)+' · 异常 '+Number(job.failed_accounts||0);
  document.getElementById('quota-activation-page').textContent=quotaActivationPage+' / '+pageCount;
  document.getElementById('quota-activation-prev').disabled=quotaActivationPage<=1;
  document.getElementById('quota-activation-next').disabled=quotaActivationPage>=pageCount;
  quotaActivationResultsEl.innerHTML=pageRows.map(row=>{
    const checked=!isRun&&quotaActivationSelected.has(row.auth_index)?' checked':'';
    const disabled=isRun||(!row.eligible&&!forceDiscovery)?' disabled':'';
    const result=quotaActivationResultText(isRun?firstText(row.status,row.reason):firstText(row.reason,row.status));
    return '<tr><td><input type="checkbox" data-activation-auth="'+esc(row.auth_index||'')+'"'+checked+disabled+' aria-label="选择账号"></td>'+
      '<td><span class="quota-activation-account"><b>'+esc(firstText(row.name,row.email,row.source,row.auth_index))+'</b><small>'+esc(row.auth_index||'')+'</small></span></td>'+
      '<td>'+quotaActivationWindowTransitionHTML(row.before&&row.before.primary,row.after&&row.after.primary)+'</td><td>'+quotaActivationWindowTransitionHTML(row.before&&row.before.secondary,row.after&&row.after.secondary)+'</td>'+
      '<td class="quota-activation-reason '+((row.status==='sent_unknown'||row.status==='partial'||row.status==='failed_before_send'||row.status==='failed')?'warn':'')+'"><b>'+esc(result||'-')+'</b>'+(row.error?'<br><small>'+esc(row.error)+'</small>':'')+'</td></tr>';
  }).join('')||'<tr><td colspan="5" class="muted">暂无账号</td></tr>';
  applyLocale();syncQuotaActivationRunButton();
}
function quotaActivationResultText(value){
  const labels={eligible:'符合条件',not_selected:'未选择',wrong_provider:'Provider 不匹配',disabled:'账号已禁用',expired:'账号已过期',unavailable:'账号不可用',unstable_identity:'账号身份不稳定',missing_credential:'缺少可用凭据',quota_read_failed:'额度读取失败',unknown_quota:'额度存在性未知或数据矛盾',primary_not_fresh:'Primary 上报窗口不新鲜',secondary_not_fresh:'Secondary 上报窗口不新鲜',duplicate_cycle:'尚未确认活跃窗口已刷新，且安全边界尚未到达',cycle_state_failed:'额度周期状态读取失败',inventory_changed:'预览后账号清单已变化',no_longer_eligible:'账号已不再符合条件',preview_not_eligible:'预览时不符合条件',queued:'排队中',revalidating:'重新校验中',reserved:'已保留周期',dispatched:'已发送',verified:'所有上报窗口均已验证',partial:'仅部分上报窗口已验证',failed_before_send:'未获得成功模型响应',sent_unknown:'已发送但验证未知',failed:'失败',skipped:'跳过'};
  return labels[value]||value||'-';
}
function quotaActivationWindowTransitionHTML(before,after){
  if(!after)return quotaActivationWindowHTML(before);
  return '<span class="quota-activation-transition">'+quotaActivationWindowHTML(before)+'<b aria-hidden="true">→</b>'+quotaActivationWindowHTML(after)+'</span>';
}
function quotaActivationWindowHTML(window){
  if(!window||!window.presence||window.presence==='unknown')return '<span class="muted">存在性未知</span>';
  if(window.presence==='absent')return '<span class="muted">明确未上报</span>';
  if(window.presence!=='present')return '<span class="muted">存在性未知</span>';
  const pctValue=window.used_percent==null?'?':Number(window.used_percent).toFixed(2)+'%';
  const tokens=window.used_tokens==null?'':(' · '+Number(window.used_tokens)+' tok');
  const duration=window.limit_window_seconds==null?'?':quotaActivationDurationText(window.limit_window_seconds);
  const countdown=window.reset_after_seconds==null?'?':quotaActivationDurationText(window.reset_after_seconds);
  return '<span class="quota-activation-window"><b>'+esc(pctValue+tokens)+'</b><small>'+esc('周期 '+duration+' · 倒计时 '+countdown)+'</small><small>'+esc(resetText(window.reset_at))+'</small></span>';
}
function quotaActivationDurationText(seconds){
  seconds=Math.max(0,Number(seconds)||0);
  if(seconds%86400===0)return (seconds/86400)+'d';
  if(seconds%3600===0)return (seconds/3600)+'h';
  if(seconds%60===0)return (seconds/60)+'m';
  return seconds+'s';
}
function syncQuotaActivationControls(){
  document.getElementById('quota-activation-preview').disabled=quotaActivationBusy;
  document.getElementById('quota-activation-force').disabled=quotaActivationBusy;
  syncQuotaActivationRunButton();
}
function syncQuotaActivationRunButton(){
  const preview=quotaActivationPreview;
  const selected=selectedQuotaActivationIndexes();
  const modeMatches=!!preview&&!!preview.force===document.getElementById('quota-activation-force').checked;
  document.getElementById('quota-activation-run').disabled=quotaActivationBusy||!preview||!modeMatches||preview.state!=='completed'||!preview.confirmation_token||!selected.length||!document.getElementById('quota-activation-ack').checked;
}
async function runQuotaActivation(){
  if(quotaActivationBusy||!quotaActivationPreview)return;
  const selected=selectedQuotaActivationIndexes();
  if(!selected.length||!document.getElementById('quota-activation-ack').checked)return;
  const warning=quotaActivationPreview.force?'强制模式会对选中账号发送真实 Codex 请求。确认仅执行一次？':'将对选中的新鲜账号发送最小真实 Codex 请求。确认仅执行一次？';
  if(!window.confirm(tr(warning)))return;
  quotaActivationBusy=true;syncQuotaActivationControls();setQuotaActivationStatus('正在启动一次性额度请求...','');
  try{
    const started=await quotaActivationJSON(managementQuotaActivationRunApi,{method:'POST',body:JSON.stringify({preview_id:quotaActivationPreview.id,confirmation_token:quotaActivationPreview.confirmation_token,auth_indexes:selected})});
    await pollQuotaActivation(started.poll_url,'run');
  }catch(e){quotaActivationBusy=false;setQuotaActivationStatus('额度启动执行失败：'+e.message,'bad');syncQuotaActivationControls()}
}
function openLogExportModal(){
  populateLogExportFilters();
  const earliest=lastData?.diagnostics?.database?.earliest_detail_at;
  setLogExportStatus(earliest?tr('最早可查明细')+' '+new Date(earliest).toLocaleString():tr('暂无请求记录'),'');
  logExportModal.hidden=false;
  setTimeout(()=>document.getElementById('log-export-account').focus(),0);
}
function closeLogExportModal(){logExportModal.hidden=true}
function setLogExportStatus(text,tone){logExportStatusEl.classList.remove('ok','warn','bad');if(tone)logExportStatusEl.classList.add(tone);logExportStatusEl.textContent=tr(text)}
function populateSelect(id,values,allLabel){
  const el=document.getElementById(id);
  const current=el.value;
  const opts=['<option value="">'+esc(tr(allLabel))+'</option>'].concat([...new Set(values.filter(Boolean))].sort((a,b)=>a.localeCompare(b)).map(v=>'<option value="'+esc(v)+'">'+esc(v)+'</option>'));
  el.innerHTML=opts.join('');
  if(values.includes(current))el.value=current;
}
function logExportContextRows(){
  const data=lastData||{};
  const ctx=currentLogExportScope();
  if(ctx.scope==='codex')return {accounts:data.accounts||[],recent:data.recent||[],providers:[],models:data.models||[]};
  if(ctx.scope==='xai')return {accounts:data.xai_accounts||[],recent:data.xai_recent||[],providers:[],models:data.xai_models||[]};
  if(ctx.scope==='claude')return {accounts:data.claude_accounts||[],recent:data.claude_recent||[],providers:[],models:data.claude_models||[]};
  if(ctx.scope==='provider'){
    const name=ctx.provider;
    return {
      accounts:(data.key_summaries||[]).filter(r=>(r.provider_names||r.provider||'').includes(name)),
      recent:(data.provider_recent||[]).filter(r=>providerEquals(r,name)),
      providers:(data.providers||[]).filter(r=>providerEquals(r,name)),
      models:(data.provider_models||[]).filter(r=>providerEquals(r,name))
    };
  }
  return {accounts:data.key_summaries||[],recent:data.provider_recent||[],providers:data.providers||[],models:data.provider_models||[]};
}
function populateLogExportFilters(){
  const rows=logExportContextRows();
  populateSelect('log-export-account',rows.accounts.map(r=>firstText(r.key_id,r.auth_file,r.auth_index,r.email,r.source,r.auth_id,r.name)), '全部账号');
  populateSelect('log-export-provider',rows.providers.map(r=>r.provider).concat(rows.recent.map(r=>r.provider)), '全部接入点');
  populateSelect('log-export-model',rows.models.map(r=>r.model).concat(rows.recent.map(r=>firstText(r.alias,r.model))), '全部模型');
  const ctx=currentLogExportScope();
  if(ctx.scope==='provider'&&ctx.provider)document.getElementById('log-export-provider').value=ctx.provider;
}
async function downloadLogExport(){
  const ctx=currentLogExportScope();
  const format=document.getElementById('log-export-format').value||'csv';
  const params=new URLSearchParams();
  params.set('window',document.getElementById('window').value);
  params.set('limit','20000');
  params.set('type','logs');
  params.set('format',format);
  params.set('scope',ctx.scope==='provider'&&!historicalDetail?'module':ctx.scope);
  const provider=firstText(document.getElementById('log-export-provider').value,ctx.provider);
  if(provider)params.set('provider',provider);
  for(const pair of [['account','log-export-account'],['date','log-export-date'],['model','log-export-model'],['status','log-export-status']]){
    const value=document.getElementById(pair[1]).value;
    if(value)params.set(pair[0],value);
  }
  const key=managementKey();
  if(!key){showFallbackKeyInput();setLogExportStatus('请填写备用 CPA 管理密钥后导出。','warn');return}
  safeStorageSet(safeSessionStorage(),'cpa_token_usage_key',key);
  setLogExportStatus('正在导出日志...','');
  const res=await fetch(managementExportApi+'?'+params.toString(),{headers:{Authorization:'Bearer '+key}});
  if(!res.ok){
    if(res.status===401)rejectManagementKey(key);
    setLogExportStatus('导出失败：'+res.status,'bad');
    return;
  }
  const blob=await res.blob();
  const url=URL.createObjectURL(blob);
  const a=document.createElement('a');
  const date=document.getElementById('log-export-date').value||document.getElementById('window').value;
  a.href=url; a.download='codex-token-usage-logs-'+ctx.scope+'-'+date+'.'+format; document.body.appendChild(a); a.click(); a.remove();
  URL.revokeObjectURL(url);
  setLogExportStatus('导出完成。','ok');
}
function languageStorageKey(){return 'cpa_token_usage_language'}
function safeLocalStorage(){try{return window.localStorage}catch(e){return null}}
function safeSessionStorage(){try{return window.sessionStorage}catch(e){return null}}
function safeStorageGet(storage,key){try{return storage?storage.getItem(key):null}catch(e){return null}}
function safeStorageSet(storage,key,value){try{if(storage)storage.setItem(key,value)}catch(e){}}
function safeStorageRemove(storage,key){try{if(storage)storage.removeItem(key)}catch(e){}}
function languageMode(){
  const mode=safeStorageGet(safeLocalStorage(),languageStorageKey())||safeStorageGet(safeSessionStorage(),languageStorageKey())||(languageEl&&languageEl.value)||'zh';
  return mode==='en'?'en':'zh';
}
function effectiveLanguage(){
  return languageMode();
}
function initLanguageControl(){
  if(!languageEl)return;
  languageEl.value=languageMode();
  languageEl.onchange=()=>{
    const value=languageEl.value||'zh';
    safeStorageSet(safeLocalStorage(),languageStorageKey(),value);safeStorageSet(safeSessionStorage(),languageStorageKey(),value);
    refreshLanguage(true);
  };
}
function initBatchProxyControl(){
  document.getElementById('batch-proxy-open').onclick=openBatchProxyModal;
  document.getElementById('batch-proxy-close').onclick=closeBatchProxyModal;
  document.getElementById('batch-proxy-clear').onclick=clearBatchProxy;
  document.getElementById('batch-proxy-preview').onclick=previewBatchProxyTargets;
  document.getElementById('batch-proxy-apply').onclick=applyBatchProxy;
  batchProxyModal.addEventListener('click',e=>{if(e.target===batchProxyModal)closeBatchProxyModal()});
  document.addEventListener('keydown',e=>{if(e.key==='Escape'&&!batchProxyModal.hidden)closeBatchProxyModal()});
}
let retryImportIndexes=[];
let retryImportText='';
function resetImportRetry(){
  retryImportIndexes=[];retryImportText='';
  document.getElementById('auth-import-retry').hidden=true;
}
function initAuthImportControl(){
  document.getElementById('auth-import-retry').onclick=()=>commitAuthImport(true);
  authImportTextEl.addEventListener('input',resetImportRetry);
  document.getElementById('auth-import-open').onclick=openAuthImportModal;
  document.getElementById('auth-import-close').onclick=closeAuthImportModal;
  document.getElementById('auth-import-clear').onclick=clearAuthImport;
  document.getElementById('auth-import-preview').onclick=previewAuthImport;
  document.getElementById('auth-import-commit').onclick=()=>commitAuthImport(false);
  document.getElementById('auth-import-files').onchange=readAuthImportFiles;
  authImportModal.addEventListener('click',e=>{if(e.target===authImportModal)closeAuthImportModal()});
  document.addEventListener('keydown',e=>{if(e.key==='Escape'&&!authImportModal.hidden)closeAuthImportModal()});
}
function initInvalidAuthControl(){
  document.getElementById('invalid-auth-card').onclick=openInvalidAuthModal;
  document.getElementById('invalid-auth-close').onclick=closeInvalidAuthModal;
  document.getElementById('invalid-auth-close-bottom').onclick=closeInvalidAuthModal;
  document.getElementById('invalid-auth-refresh').onclick=async()=>{setInvalidAuthStatus('正在刷新 401 账号...','');await load(true,true);renderInvalidAuthModal()};
  document.getElementById('invalid-auth-delete-all').onclick=deleteAllInvalidAuths;
  document.getElementById('invalid-auth-select-page').onclick=selectCurrentInvalidAuthPage;
  document.getElementById('invalid-auth-delete-selected').onclick=deleteSelectedInvalidAuths;
  document.getElementById('invalid-auth-prev').onclick=()=>{invalidAuthPage=Math.max(1,invalidAuthPage-1);renderInvalidAuthModal()};
  document.getElementById('invalid-auth-next').onclick=()=>{invalidAuthPage=invalidAuthPage+1;renderInvalidAuthModal()};
  document.getElementById('invalid-auth-list').addEventListener('click',handleInvalidAuthListClick);
  invalidAuthOAuthUrlEl.addEventListener('click',handleInvalidAuthOAuthLinkClick);
  invalidAuthModal.addEventListener('click',e=>{if(e.target===invalidAuthModal)closeInvalidAuthModal()});
  document.addEventListener('keydown',e=>{if(e.key==='Escape'&&!invalidAuthModal.hidden)closeInvalidAuthModal()});
}
function initWorkspaceDeactivatedControl(){
  document.getElementById('workspace-deactivated-card').onclick=openWorkspaceDeactivatedModal;
  document.getElementById('workspace-deactivated-close').onclick=closeWorkspaceDeactivatedModal;
  document.getElementById('workspace-deactivated-close-bottom').onclick=closeWorkspaceDeactivatedModal;
  document.getElementById('workspace-deactivated-refresh').onclick=async()=>{setWorkspaceDeactivatedStatus('正在刷新 402 账号...','');await load(true,true);renderWorkspaceDeactivatedModal()};
  document.getElementById('workspace-deactivated-delete-all').onclick=deleteAllWorkspaceDeactivatedAuths;
  document.getElementById('workspace-deactivated-select-page').onclick=selectCurrentWorkspaceDeactivatedPage;
  document.getElementById('workspace-deactivated-delete-selected').onclick=deleteSelectedWorkspaceDeactivatedAuths;
  document.getElementById('workspace-deactivated-prev').onclick=()=>{workspaceDeactivatedPage=Math.max(1,workspaceDeactivatedPage-1);renderWorkspaceDeactivatedModal()};
  document.getElementById('workspace-deactivated-next').onclick=()=>{workspaceDeactivatedPage=workspaceDeactivatedPage+1;renderWorkspaceDeactivatedModal()};
  document.getElementById('workspace-deactivated-list').addEventListener('click',handleWorkspaceDeactivatedListClick);
  workspaceDeactivatedModal.addEventListener('click',e=>{if(e.target===workspaceDeactivatedModal)closeWorkspaceDeactivatedModal()});
  document.addEventListener('keydown',e=>{if(e.key==='Escape'&&!workspaceDeactivatedModal.hidden)closeWorkspaceDeactivatedModal()});
}
function initAutobanReleaseControl(){
  document.getElementById('autoban-release-card').onclick=openAutobanReleaseModal;
  document.getElementById('autoban-release-close').onclick=closeAutobanReleaseModal;
  document.getElementById('autoban-release-close-bottom').onclick=closeAutobanReleaseModal;
  document.getElementById('autoban-release-refresh').onclick=async()=>{setAutobanReleaseStatus('正在刷新 429 账号...','');await load(true,true);renderAutobanReleaseModal()};
  document.getElementById('autoban-release-all').onclick=releaseAllAutobans;
  document.getElementById('autoban-release-select-page').onclick=selectCurrentAutobanReleasePage;
  document.getElementById('autoban-release-selected').onclick=releaseSelectedAutobans;
  document.getElementById('autoban-release-prev').onclick=()=>{autobanReleasePage=Math.max(1,autobanReleasePage-1);renderAutobanReleaseModal()};
  document.getElementById('autoban-release-next').onclick=()=>{autobanReleasePage=autobanReleasePage+1;renderAutobanReleaseModal()};
  document.getElementById('autoban-release-list').addEventListener('click',handleAutobanReleaseListClick);
  autobanReleaseModal.addEventListener('click',e=>{if(e.target===autobanReleaseModal)closeAutobanReleaseModal()});
  document.addEventListener('keydown',e=>{if(e.key==='Escape'&&!autobanReleaseModal.hidden)closeAutobanReleaseModal()});
}
function openBatchProxyModal(){
  setBatchProxyStatus('等待输入代理地址。','');
  batchProxyModal.hidden=false;
  setTimeout(()=>batchProxyUrlEl.focus(),0);
}
function openAuthImportModal(){
  setAuthImportStatus(authImportTextEl.value?'账号内容已就绪，可以识别预览。':'等待粘贴或选择账号文件。','');
  authImportModal.hidden=false;
  setTimeout(()=>authImportTextEl.focus(),0);
}
function closeAuthImportModal(){authImportModal.hidden=true}
function clearAuthImport(){
  resetImportRetry();
  authImportTextEl.value='';
  document.getElementById('auth-import-files').value='';
  authImportResultsEl.innerHTML='';
  setAuthImportStatus('已清空，等待新的账号内容。','ok');
}
function closeBatchProxyModal(){batchProxyModal.hidden=true}
function openInvalidAuthModal(){
	invalidAuthPage=1;
	invalidAuthOAuthUrlEl.hidden=true;
	renderInvalidAuthModal();
	invalidAuthModal.hidden=false;
	setTimeout(()=>document.getElementById(isXAIPool()?'invalid-auth-refresh':'invalid-auth-delete-selected').focus(),0);
}
function closeInvalidAuthModal(){invalidAuthModal.hidden=true}
function openWorkspaceDeactivatedModal(){
	workspaceDeactivatedPage=1;
	renderWorkspaceDeactivatedModal();
	workspaceDeactivatedModal.hidden=false;
	setTimeout(()=>document.getElementById(isXAIPool()?'workspace-deactivated-refresh':'workspace-deactivated-delete-selected').focus(),0);
}
function closeWorkspaceDeactivatedModal(){workspaceDeactivatedModal.hidden=true}
function openAutobanReleaseModal(){
	autobanReleasePage=1;
	renderAutobanReleaseModal();
	autobanReleaseModal.hidden=false;
	setTimeout(()=>document.getElementById(isXAIPool()?'autoban-release-refresh':'autoban-release-selected').focus(),0);
}
function closeAutobanReleaseModal(){autobanReleaseModal.hidden=true}
function batchProxyKey(){
  const key=managementKey();
  if(key){keyEl.value=key;safeStorageSet(safeSessionStorage(),'cpa_token_usage_key',key)}
  return key;
}
function showFallbackKeyInput(){
  keyEl.classList.add('on');
  keyEl.focus();
}
function missingBatchProxyKey(){
  showFallbackKeyInput();
  setBatchProxyStatus('请在页面顶部填写 CPA 管理密钥后重试。','warn');
}
function missingInvalidAuthKey(){
  showFallbackKeyInput();
  setInvalidAuthStatus('请在页面顶部填写 CPA 管理密钥后重试。','warn');
}
function managementKey(){
  const typed=firstText(keyEl.value);
  const rejected=recentRejectedManagementKey();
  let key=typed;
  if(!key){
    for(const candidate of [safeStorageGet(safeSessionStorage(),'cpa_token_usage_key'),rememberKeyEl.checked&&safeStorageGet(safeLocalStorage(),deviceKey),!ignoreHostKey&&cpaStoredManagementKey()]){
      const value=candidate?firstText(candidate):'';
      if(value&&value!==rejected){key=value;break}
    }
  }
  if(key){
    keyEl.value=key;
    safeStorageSet(safeSessionStorage(),'cpa_token_usage_key',key);
    safeStorageRemove(safeSessionStorage(),'cpa_token_usage_rejected_key');
    safeStorageRemove(safeSessionStorage(),'cpa_token_usage_rejected_at');
    keyEl.classList.remove('on');
  }
  return key;
}
function recentRejectedManagementKey(){
  const storage=safeSessionStorage();
  const key=safeStorageGet(storage,'cpa_token_usage_rejected_key')||'';
  if(!key)return '';
  const ts=Number(safeStorageGet(storage,'cpa_token_usage_rejected_at')||0);
  if(!ts||Date.now()-ts>5*60*1000){
    safeStorageRemove(storage,'cpa_token_usage_rejected_key');
    safeStorageRemove(storage,'cpa_token_usage_rejected_at');
    return '';
  }
  return key;
}
function rejectManagementKey(key){
  if(!key||keyEl.value!==key)return;
  if(safeStorageGet(safeLocalStorage(),deviceKey)===key)safeStorageRemove(safeLocalStorage(),deviceKey);
  if(key)safeStorageSet(safeSessionStorage(),'cpa_token_usage_rejected_key',key);
  if(key)safeStorageSet(safeSessionStorage(),'cpa_token_usage_rejected_at',String(Date.now()));
  safeStorageRemove(safeSessionStorage(),'cpa_token_usage_key');
  keyEl.value='';
  showFallbackKeyInput();
}
function cpaStoredManagementKey(){
  return firstText(
    readCPAStorageValue(safeSessionStorage(),'managementKey'),
    readCPAStorageValue(safeLocalStorage(),'managementKey'),
    readCPAAuthStoreKey(safeSessionStorage()),
    readCPAAuthStoreKey(safeLocalStorage())
  );
}
function readCPAAuthStoreKey(storage){
  const auth=readCPAStorageValue(storage,'cli-proxy-auth');
  if(!auth||typeof auth!=='object')return '';
  return firstText(auth.state&&auth.state.managementKey,auth.managementKey);
}
function readCPAStorageValue(storage,name){
  if(!storage)return null;
  const raw=readStorageText(storage,name);
  if(!raw)return null;
  const decoded=decodeCPAStorage(raw);
  return parseStoredValue(decoded||raw);
}
function readStorageText(storage,name){
  try{return String(storage.getItem(name)||'').trim()}catch(e){return ''}
}
function parseStoredValue(value){
  if(!value)return null;
  try{return JSON.parse(value)}catch(e){return value}
}
function decodeCPAStorage(value){
  if(!value||!value.startsWith(cpaStoragePrefix))return value;
  try{
    const data=Uint8Array.from(atob(value.slice(cpaStoragePrefix.length)),c=>c.charCodeAt(0));
    const key=new TextEncoder().encode(cpaSecureStorageSalt+'|'+window.location.host+'|'+navigator.userAgent);
    const out=new Uint8Array(data.length);
    for(let i=0;i<data.length;i++)out[i]=data[i]^key[i%key.length];
    return new TextDecoder().decode(out);
  }catch(e){return ''}
}
function setBatchProxyStatus(text,tone){
  batchProxyStatusEl.textContent=tr(text);
  batchProxyStatusEl.classList.remove('ok','warn','bad');
  if(tone)batchProxyStatusEl.classList.add(tone);
}
function setInvalidAuthStatus(text,tone){
  invalidAuthStatusEl.textContent=tr(text);
  invalidAuthStatusEl.classList.remove('ok','warn','bad');
  if(tone)invalidAuthStatusEl.classList.add(tone);
}
function setWorkspaceDeactivatedStatus(text,tone){
  workspaceDeactivatedStatusEl.textContent=tr(text);
  workspaceDeactivatedStatusEl.classList.remove('ok','warn','bad');
  if(tone)workspaceDeactivatedStatusEl.classList.add(tone);
}
function setAutobanReleaseStatus(text,tone){
  autobanReleaseStatusEl.textContent=tr(text);
  autobanReleaseStatusEl.classList.remove('ok','warn','bad');
  if(tone)autobanReleaseStatusEl.classList.add(tone);
}
function setAuthDeleteProgress(el,text,tone,percent){
  const pct=Math.max(0,Math.min(100,Number(percent)||0));
  el.classList.remove('ok','warn','bad');
  if(tone)el.classList.add(tone);
  el.innerHTML='<div class="modal-progress-status"><span>'+esc(tr(text))+'</span><b>'+pct+'%</b></div><div class="modal-progress" aria-hidden="true"><span style="width:'+pct+'%"></span></div>';
}
function setAuthDeleteButtonsDisabled(prefix,disabled){
  ['delete-all','delete-selected','all','selected','select-page','refresh','prev','next','close','close-bottom'].forEach(suffix=>{
    const el=document.getElementById(prefix+'-'+suffix);
    if(el)el.disabled=disabled;
  });
}
function setAuthDeleteBusy(prefix,busy){
  if(prefix==='invalid-auth')invalidAuthDeleting=busy;
  if(prefix==='workspace-deactivated')workspaceDeactivatedDeleting=busy;
  if(prefix==='autoban-release')autobanReleaseBusy=busy;
  setAuthDeleteButtonsDisabled(prefix,busy);
  document.querySelectorAll('#'+prefix+'-list button,#'+prefix+'-list input').forEach(el=>{el.disabled=busy});
}
function xaiManagementRows(states){
  const data=poolData();
  const accounts=data.accounts||[];
  const wanted=new Set(states||[]);
  return (data.autobans||[]).filter(row=>wanted.has(String(row&&row.state||''))).map(row=>{
    const account=accounts.find(candidate=>sameAuthIdentity(row,candidate));
    const merged=Object.assign({},account||{},row||{});
    merged.auth_id=firstText(row&&row.auth_id,account&&account.auth_id);
    merged.auth_index=firstText(row&&row.auth_index,account&&account.auth_index);
    merged.source=firstText(row&&row.source,account&&account.source);
    merged.auth_file=firstText(row&&row.auth_file,account&&account.auth_file);
    return merged;
  });
}
function invalidAuthRows(){
  if(isXAIPool())return xaiManagementRows(['unauthorized']).map(row=>Object.assign({},row,{invalid_auth:true,invalid_auth_at:firstText(row.observed_at_text,row.banned_at_text),invalid_auth_reason:firstText(row.reason,'401 unauthorized'),last_status_code:Number(row.last_status_code||401),auth_source_kind:invalidAuthSourceKind(row)}));
  const accounts=(lastData&&lastData.accounts)||[];
  const invalids=(lastData&&lastData.invalid_auths)||[];
  const out=[];
  const seen=new Set();
  const add=(row,account)=>{
    const merged=Object.assign({},row||{},account||{});
    merged.auth_id=firstText(row&&row.auth_id,account&&account.auth_id);
    merged.auth_index=firstText(row&&row.auth_index,account&&account.auth_index);
    merged.source=firstText(row&&row.source,account&&account.source);
    merged.invalid_auth=true;
    merged.invalid_auth_at=firstText(row&&row.invalidated_at_text,row&&row.invalid_auth_at,account&&account.invalid_auth_at);
    merged.invalid_auth_reason=firstText(row&&row.reason,row&&row.invalid_auth_reason,account&&account.invalid_auth_reason,'401 unauthorized');
    merged.last_status_code=Number(firstText(row&&row.last_status_code,account&&account.invalid_auth_status_code,0));
    merged.auth_file=firstText(row&&row.auth_file,account&&account.auth_file);
    merged.auth_source_kind=invalidAuthSourceKind(Object.assign({},account||{},row||{},merged));
    if(!is401InvalidAuthRow(merged))return;
    const key=invalidAuthKey(merged);
    if(seen.has(key))return;
    seen.add(key);
    out.push(merged);
  };
  invalids.forEach(row=>{
    const account=accounts.find(acc=>sameStableAuthIdentity(row,acc));
    add(row,account);
  });
  accounts.filter(r=>r.invalid_auth&&is401InvalidAuthRow(r)).forEach(row=>add(row,row));
  const order={file:0,runtime_only:1,legacy:2};
  out.sort((a,b)=>(order[invalidAuthSourceKind(a)]-order[invalidAuthSourceKind(b)])||(Date.parse(firstText(b.invalid_auth_at,b.invalidated_at_text,0))-Date.parse(firstText(a.invalid_auth_at,a.invalidated_at_text,0))));
  return out;
}
function workspaceDeactivatedRows(){
  if(isXAIPool())return xaiManagementRows(['forbidden']).map(row=>Object.assign({},row,{workspace_deactivated:true,workspace_deactivated_at:firstText(row.observed_at_text,row.banned_at_text),workspace_deactivated_reason:firstText(row.reason,'xAI access denied')}));
  const accounts=(lastData&&lastData.accounts)||[];
  const rows=(lastData&&lastData.workspace_deactivated_auths)||[];
  const out=[];
  const seen=new Set();
  const add=(row,account)=>{
    const merged=Object.assign({},row||{},account||{});
    merged.workspace_deactivated=true;
    merged.workspace_deactivated_at=firstText(row&&row.invalidated_at_text,row&&row.workspace_deactivated_at,account&&account.workspace_deactivated_at);
    merged.workspace_deactivated_reason=firstText(row&&row.reason,row&&row.workspace_deactivated_reason,account&&account.workspace_deactivated_reason,'402 deactivated_workspace');
    merged.auth_file=firstText(row&&row.auth_file,account&&account.auth_file,row&&row.auth_id,row&&row.auth_index);
    const key=workspaceDeactivatedKey(merged);
    if(seen.has(key))return;
    seen.add(key);
    out.push(merged);
  };
  rows.forEach(row=>{
    const account=accounts.find(acc=>sameAuthIdentity(row,acc));
    add(row,account);
  });
  accounts.filter(r=>r.workspace_deactivated).forEach(row=>add(row,row));
  out.sort((a,b)=>Date.parse(firstText(b.workspace_deactivated_at,b.invalidated_at_text,0))-Date.parse(firstText(a.workspace_deactivated_at,a.invalidated_at_text,0)));
  return out;
}
function autobanReleaseRows(){
  if(isXAIPool())return sortAutobansByRemaining(xaiManagementRows(['free_usage_exhausted','rate_limited']));
  return sortAutobansByRemaining(((lastData&&lastData.autobans)||[]).filter(is429Autoban));
}
function sameAuthIdentity(a,b){
  const strictA=strictAuthAliases(a);
  const strictB=strictAuthAliases(b);
  if(strictA.length||strictB.length){
    const set=new Set(strictA);
    return strictB.some(v=>set.has(v));
  }
  const aliases=new Set(accountAliases(a));
  return accountAliases(b).some(v=>aliases.has(v));
}
function sameStableAuthIdentity(a,b){
	const authIDA=stableAuthIdentityValue(a&&a.auth_id);
	const authIDB=stableAuthIdentityValue(b&&b.auth_id);
	if(authIDA&&authIDB&&authIDA===authIDB)return true;
	const authIndexA=stableAuthIdentityValue(a&&a.auth_index);
	const authIndexB=stableAuthIdentityValue(b&&b.auth_index);
	if(authIndexA&&authIndexB&&authIndexA===authIndexB)return true;
	const fileA=String(fileNameOnly(a&&a.auth_file)).trim().toLowerCase();
	const fileB=String(fileNameOnly(b&&b.auth_file)).trim().toLowerCase();
	return !!fileA&&!!fileB&&fileA===fileB;
}
function stableAuthIdentityValue(value){
	value=String(value||'').trim().toLowerCase();
	return value&&value.indexOf('@')<0?value:'';
}
function accountAliases(r){
  return [r&&r.auth_id,r&&r.auth_index,r&&r.source,r&&r.email,r&&r.name,r&&r.auth_file].flatMap(authAliasVariants).filter(Boolean);
}
function strictAuthAliases(r){
  const values=[r&&r.auth_file,r&&r.chatgpt_account_id];
  ['auth_id','auth_index','source'].forEach(k=>{
    const v=String((r&&r[k])||'').trim();
    if(/\.json$/i.test(fileNameOnly(v)))values.push(v);
  });
  if(r&&r.auth_file&&r.auth_index)values.push(r.auth_index);
  return values.flatMap(authAliasVariants).filter(Boolean);
}
function authAliasVariants(value){
  value=String(value||'').trim().toLowerCase();
  if(!value)return [];
  const slash=value.split(/[\\/]/).pop();
  const out=[value,slash];
  for(const v of [value,slash]){
    if(v.endsWith('.json'))out.push(v.slice(0,-5));
    if(v.endsWith('.cpa.json'))out.push(v.slice(0,-9),v.slice(0,-4));
  }
  return [...new Set(out)];
}
function invalidAuthSourceKind(r){
  const explicit=String(firstText(r&&r.auth_source_kind,r&&r.source_kind)).trim().toLowerCase().replace(/-/g,'_');
  if(explicit==='file'||explicit==='runtime_only'||explicit==='legacy')return explicit;
  if(r&&r.runtime_only)return 'runtime_only';
  const source=String(r&&r.source||'').trim().toLowerCase();
  if(source==='memory'||source==='runtime'||source==='runtime_only')return 'runtime_only';
  return invalidAuthFileName(r)?'file':'legacy';
}
function is401InvalidAuthRow(r){
  const code=Number(firstText(r&&r.last_status_code,r&&r.invalid_auth_status_code,0));
  if(code)return code===401;
  const reason=String(firstText(r&&r.reason,r&&r.invalid_auth_reason)).toLowerCase();
  return !(/(^|\D)403(\D|$)/.test(reason)||reason.includes('forbidden')||reason.includes('permission denied'));
}
function invalidAuthKey(r){return firstText(r&&r.state_key,r&&r.auth_id,r&&r.auth_file,r&&r.auth_index,r&&r.source,'invalid-auth')}
function invalidAuthFileName(r){const name=fileNameOnly(firstText(r.auth_file));return /\.json$/i.test(name)?name:''}
function invalidAuthResolveID(r){return firstText(r&&r.auth_id)}
function invalidAuthActionKind(r){
  const sourceKind=invalidAuthSourceKind(r);
  if(sourceKind==='file'&&invalidAuthResolveID(r)&&invalidAuthFileName(r))return 'file';
  if(sourceKind==='runtime_only'&&invalidAuthResolveID(r))return 'runtime_only';
  return 'legacy';
}
function invalidAuthActionable(r){return invalidAuthActionKind(r)!=='legacy'}
function workspaceDeactivatedKey(r){return firstText(r.auth_file,r.auth_id,r.auth_index,r.source,r.email,r.name,'workspace-deactivated')}
function workspaceDeactivatedFileName(r){const name=fileNameOnly(firstText(r.auth_file));return /\.json$/i.test(name)?name:''}
function autobanReleaseKey(r){return firstText(r.auth_file,r.auth_id,r.auth_index,r.source,'autoban-release')}
function xaiStateKey(r){return firstText(r&&r.state_key)}
function xaiStateActionKind(r){
  const sourceKind=invalidAuthSourceKind(r);
  if(sourceKind==='file'&&xaiStateKey(r)&&invalidAuthFileName(r))return 'file';
  if(sourceKind==='runtime_only'&&xaiStateKey(r)&&firstText(r.auth_id,r.auth_index))return 'runtime_only';
  return 'legacy';
}
function xaiStateActionable(r){return xaiStateActionKind(r)!=='legacy'}
function fileNameOnly(value){value=String(value||'').trim();if(!value)return '';return value.split(/[\\/]/).pop()}
function fileNameSet(names){return new Set((names||[]).map(fileNameOnly).filter(Boolean))}
function removeAuthFilesFromCurrentData(names){
  if(!lastData)return;
  const removed=fileNameSet(names);
  if(!removed.size)return;
  const keep=row=>!removed.has(fileNameOnly(firstText(row&&row.auth_file,row&&row.auth_id,row&&row.auth_index)));
  if(Array.isArray(lastData.invalid_auths))lastData.invalid_auths=lastData.invalid_auths.filter(keep);
  if(Array.isArray(lastData.workspace_deactivated_auths))lastData.workspace_deactivated_auths=lastData.workspace_deactivated_auths.filter(keep);
  if(Array.isArray(lastData.autobans))lastData.autobans=lastData.autobans.filter(keep);
  if(Array.isArray(lastData.accounts)){
    lastData.accounts=lastData.accounts.filter(row=>keep(row)).map(row=>{
      const next=Object.assign({},row);
      if(removed.has(fileNameOnly(next.auth_file))){
        next.invalid_auth=false;
        next.workspace_deactivated=false;
      }
      return next;
    });
  }
  if(Array.isArray(lastData.xai_states))lastData.xai_states=lastData.xai_states.filter(keep);
  if(Array.isArray(lastData.xai_accounts))lastData.xai_accounts=lastData.xai_accounts.filter(keep);
}
function removeAutobansFromCurrentData(rows){
  if(!lastData||!Array.isArray(lastData.autobans))return;
  const removed=new Set((rows||[]).map(autobanReleaseKey).filter(Boolean));
  if(!removed.size)return;
  lastData.autobans=lastData.autobans.filter(r=>!removed.has(autobanReleaseKey(r)));
}
function removeXAIStatesFromCurrentData(rows){
  if(!lastData)return;
  const removed=new Set((rows||[]).map(xaiStateKey).filter(Boolean));
  if(!removed.size)return;
  if(Array.isArray(lastData.xai_states))lastData.xai_states=lastData.xai_states.filter(r=>!removed.has(xaiStateKey(r)));
  if(Array.isArray(lastData.xai_accounts))lastData.xai_accounts=lastData.xai_accounts.map(row=>{
    const next=Object.assign({},row);
    const matched=(rows||[]).some(state=>sameAuthIdentity(state,row));
    if(matched){next.xai_state='';next.xai_state_reason='';next.xai_last_status_code=0}
    return next;
  });
}
function normalizeEmail(value){return String(value||'').trim().toLowerCase()}
function pagedInvalidAuthRows(){
  const rows=invalidAuthRows();
  const pages=Math.max(1,Math.ceil(rows.length/invalidAuthPageSize));
  invalidAuthPage=Math.max(1,Math.min(invalidAuthPage,pages));
  const start=(invalidAuthPage-1)*invalidAuthPageSize;
  return {rows,pages,start,pageRows:rows.slice(start,start+invalidAuthPageSize)};
}
function renderInvalidAuthModal(){
  const page=pagedInvalidAuthRows();
  const rows=page.rows;
  const xai=isXAIPool();
  document.getElementById('invalid-auth-title').textContent=xai?'xAI 401 失效账号':'管理 401 失效账号';
  document.getElementById('invalid-auth-delete-all').hidden=false;
  document.getElementById('invalid-auth-select-page').hidden=false;
  document.getElementById('invalid-auth-delete-selected').hidden=false;
  document.getElementById('invalid-auth-delete-all').textContent=xai?'处理所有 xAI 401':'处理所有 401 账号';
  document.getElementById('invalid-auth-delete-selected').textContent=xai?'处理选中 xAI 401':'处理选中';
  const actionable=rows.filter(invalidAuthActionable);
  const rowKeys=new Set(actionable.map(invalidAuthKey));
  invalidAuthSelected=new Set([...invalidAuthSelected].filter(k=>rowKeys.has(k)));
  const fileCount=rows.filter(r=>invalidAuthActionKind(r)==='file').length;
  const runtimeCount=rows.filter(r=>invalidAuthActionKind(r)==='runtime_only').length;
  const legacyCount=rows.length-fileCount-runtimeCount;
  document.getElementById('invalid-auth-summary').textContent='已选 '+invalidAuthSelected.size+' · 文件 '+fileCount+' · 运行时 '+runtimeCount+' · 不可处理 '+legacyCount+' · 共 '+rows.length+' 个';
  document.getElementById('invalid-auth-page-label').textContent=invalidAuthPage+' / '+page.pages;
  document.getElementById('invalid-auth-prev').disabled=invalidAuthPage<=1;
  document.getElementById('invalid-auth-next').disabled=invalidAuthPage>=page.pages;
  document.getElementById('invalid-auth-select-page').disabled=!page.pageRows.some(invalidAuthActionable);
  document.getElementById('invalid-auth-delete-all').disabled=actionable.length===0;
  document.getElementById('invalid-auth-delete-selected').disabled=invalidAuthSelected.size===0;
  if(invalidAuthDeleting)setAuthDeleteButtonsDisabled('invalid-auth',true);
  if(!rows.length){
    document.getElementById('invalid-auth-list').innerHTML='<div class="invalid-auth-empty">'+tr('当前没有 401 失效账号。')+'</div>';
    setInvalidAuthStatus('当前没有 401 失效账号。','ok');
	applyLocale();
    return;
  }
  document.getElementById('invalid-auth-list').innerHTML=page.pageRows.map(r=>{
    const key=invalidAuthKey(r);
    const file=invalidAuthFileName(r);
    const actionKind=invalidAuthActionKind(r);
    const sourceKind=invalidAuthSourceKind(r);
    const actionableRow=invalidAuthActionable(r);
    const checked=invalidAuthSelected.has(key)?' checked':'';
    const loginBusy=invalidAuthOAuthKey===key?' busy':'';
    const rowClass=sourceKind==='runtime_only'?' is-runtime':(actionKind==='legacy'?' is-legacy':'');
    const sourceText=sourceKind==='file'?('物理 JSON · '+(file||'文件名缺失')):sourceKind==='runtime_only'?('运行时凭据 · '+firstText(r.auth_id,r.auth_index,'-')):'历史记录 · 无可操作认证源';
    const firstAction=actionKind==='file'&&!xai?'<button class="ghost" type="button" data-invalid-login="'+esc(key)+'"'+(invalidAuthDeleting?' disabled':'')+'>OAuth 登录</button>':'<button class="ghost" type="button" disabled>'+esc(sourceKind==='runtime_only'?'仅本次运行':xai?'xAI 认证':'历史记录')+'</button>';
    const finalAction=actionKind==='file'?'<button class="ghost danger-ghost" type="button" data-invalid-delete="'+esc(key)+'"'+(invalidAuthDeleting?' disabled':'')+'>删除</button>':actionKind==='runtime_only'?'<button class="ghost danger-ghost" type="button" data-invalid-runtime-disable="'+esc(key)+'"'+(invalidAuthDeleting?' disabled':'')+'>本次运行禁用</button>':'<button class="ghost" type="button" disabled>不可删除</button>';
    return '<div class="invalid-auth-row'+rowClass+loginBusy+'" data-key="'+esc(key)+'" data-action-kind="'+esc(actionKind)+'">'+
      '<label class="invalid-auth-check"><input type="checkbox" data-invalid-check="'+esc(key)+'"'+checked+((invalidAuthDeleting||!actionableRow)?' disabled':'')+'></label>'+
      '<div class="invalid-auth-main"><b title="'+esc(accountName(r))+'">'+esc(accountName(r))+'</b><span title="'+esc(sourceText)+'">'+esc(sourceText)+'</span></div>'+
      '<div class="invalid-auth-meta"><span>'+esc(firstText(r.auth_index,'-'))+'</span><span>'+esc(firstText(r.invalid_auth_at,'-'))+'</span></div>'+
      '<div class="invalid-auth-reason" title="'+esc(r.invalid_auth_reason||'401 unauthorized')+'">'+esc(r.invalid_auth_reason||'401 unauthorized')+'</div>'+
      firstAction+finalAction+
    '</div>';
  }).join('');
	if(xai)setInvalidAuthStatus(rows.length+' 个 xAI 401 状态；可删除物理 JSON，运行时凭据仅本次运行禁用。',rows.length?'warn':'ok');
	applyLocale();
}
function pagedWorkspaceDeactivatedRows(){
  const rows=workspaceDeactivatedRows();
  const pages=Math.max(1,Math.ceil(rows.length/workspaceDeactivatedPageSize));
  workspaceDeactivatedPage=Math.max(1,Math.min(workspaceDeactivatedPage,pages));
  const start=(workspaceDeactivatedPage-1)*workspaceDeactivatedPageSize;
  return {rows,pages,start,pageRows:rows.slice(start,start+workspaceDeactivatedPageSize)};
}
function renderWorkspaceDeactivatedModal(){
  const page=pagedWorkspaceDeactivatedRows();
  const rows=page.rows;
  const xai=isXAIPool();
  document.getElementById('workspace-deactivated-title').textContent=xai?'xAI 权限拒绝账号':'管理 402 工作区失效账号';
  document.getElementById('workspace-deactivated-delete-all').hidden=false;
  document.getElementById('workspace-deactivated-select-page').hidden=false;
  document.getElementById('workspace-deactivated-delete-selected').hidden=false;
  document.getElementById('workspace-deactivated-delete-all').textContent=xai?'处理所有权限拒绝':'删除所有 402 账号';
  document.getElementById('workspace-deactivated-delete-selected').textContent=xai?'处理选中账号':'删除选中';
  const actionable=xai?rows.filter(xaiStateActionable):rows.filter(r=>!!workspaceDeactivatedFileName(r));
  const rowKeys=new Set(actionable.map(workspaceDeactivatedKey));
  workspaceDeactivatedSelected=new Set([...workspaceDeactivatedSelected].filter(k=>rowKeys.has(k)));
  document.getElementById('workspace-deactivated-summary').textContent='已选 '+workspaceDeactivatedSelected.size+' · 可处理 '+actionable.length+' · 共 '+rows.length+' 个';
  document.getElementById('workspace-deactivated-page-label').textContent=workspaceDeactivatedPage+' / '+page.pages;
  document.getElementById('workspace-deactivated-prev').disabled=workspaceDeactivatedPage<=1;
  document.getElementById('workspace-deactivated-next').disabled=workspaceDeactivatedPage>=page.pages;
  document.getElementById('workspace-deactivated-select-page').disabled=actionable.length===0;
  document.getElementById('workspace-deactivated-delete-all').disabled=actionable.length===0;
  document.getElementById('workspace-deactivated-delete-selected').disabled=workspaceDeactivatedSelected.size===0;
  if(workspaceDeactivatedDeleting)setAuthDeleteButtonsDisabled('workspace-deactivated',true);
  if(!rows.length){
    document.getElementById('workspace-deactivated-list').innerHTML='<div class="invalid-auth-empty">'+tr(xai?'当前没有 xAI 权限拒绝账号。':'当前没有 402 工作区失效账号。')+'</div>';
    setWorkspaceDeactivatedStatus(xai?'当前没有 xAI 权限拒绝账号。':'当前没有 402 工作区失效账号。','ok');
    return;
  }
  if(xai){
    document.getElementById('workspace-deactivated-list').innerHTML=page.pageRows.map(r=>{
      const key=workspaceDeactivatedKey(r); const actionKind=xaiStateActionKind(r); const actionableRow=xaiStateActionable(r); const checked=workspaceDeactivatedSelected.has(key)?' checked':'';
      const sourceText=actionKind==='file'?('物理 JSON · '+invalidAuthFileName(r)):actionKind==='runtime_only'?('运行时凭据 · '+firstText(r.auth_id,r.auth_index,'-')):'无可操作认证源';
      const actionText=actionKind==='file'?'删除':actionKind==='runtime_only'?'本次运行禁用':'不可处理';
      return '<div class="invalid-auth-row workspace-deactivated-row'+(actionKind==='runtime_only'?' is-runtime':actionKind==='legacy'?' is-legacy':'')+'" data-key="'+esc(key)+'" data-action-kind="'+esc(actionKind)+'">'+
      '<label class="invalid-auth-check"><input type="checkbox" data-workspace-check="'+esc(key)+'"'+checked+((workspaceDeactivatedDeleting||!actionableRow)?' disabled':'')+'></label>'+
      '<div class="invalid-auth-main"><b title="'+esc(accountName(r))+'">'+esc(accountName(r))+'</b><span title="'+esc(sourceText)+'">'+esc(sourceText)+'</span></div>'+
      '<div class="invalid-auth-meta"><span>HTTP '+fmt(r.last_status_code||403)+'</span><span>'+esc(firstText(r.workspace_deactivated_at,'-'))+'</span></div>'+
      '<div class="invalid-auth-reason" title="'+esc(r.workspace_deactivated_reason||'xAI access denied')+'">'+esc(r.workspace_deactivated_reason||'xAI access denied')+'</div>'+
      '<button class="ghost danger-ghost" type="button" data-workspace-delete="'+esc(key)+'"'+((workspaceDeactivatedDeleting||!actionableRow)?' disabled':'')+'>'+esc(actionText)+'</button></div>';
    }).join('');
    setWorkspaceDeactivatedStatus(rows.length+' 个 xAI 权限拒绝状态；可删除物理 JSON，运行时凭据仅本次运行禁用。','warn');
    return;
  }
  document.getElementById('workspace-deactivated-list').innerHTML=page.pageRows.map(r=>{
    const key=workspaceDeactivatedKey(r);
    const file=workspaceDeactivatedFileName(r);
    const checked=workspaceDeactivatedSelected.has(key)?' checked':'';
    const disabled=file&&!workspaceDeactivatedDeleting?'':' disabled';
    return '<div class="invalid-auth-row workspace-deactivated-row" data-key="'+esc(key)+'">'+
      '<label class="invalid-auth-check"><input type="checkbox" data-workspace-check="'+esc(key)+'"'+checked+(workspaceDeactivatedDeleting?' disabled':'')+'></label>'+
      '<div class="invalid-auth-main"><b title="'+esc(accountName(r))+'">'+esc(accountName(r))+'</b><span title="'+esc(file||'-')+'">'+esc(file||'非文件型记录')+'</span></div>'+
      '<div class="invalid-auth-meta"><span>'+esc(firstText(r.auth_index,'-'))+'</span><span>'+esc(firstText(r.workspace_deactivated_at,'-'))+'</span></div>'+
      '<div class="invalid-auth-reason" title="'+esc(r.workspace_deactivated_reason||'402 deactivated_workspace')+'">'+esc(r.workspace_deactivated_reason||'402 deactivated_workspace')+'</div>'+
      '<button class="ghost danger-ghost" type="button" data-workspace-delete="'+esc(key)+'"'+disabled+'>删除</button>'+
    '</div>';
  }).join('');
}
function pagedAutobanReleaseRows(){
  const rows=autobanReleaseRows();
  const pages=Math.max(1,Math.ceil(rows.length/autobanReleasePageSize));
  autobanReleasePage=Math.max(1,Math.min(autobanReleasePage,pages));
  const start=(autobanReleasePage-1)*autobanReleasePageSize;
  return {rows,pages,start,pageRows:rows.slice(start,start+autobanReleasePageSize)};
}
function renderAutobanReleaseModal(){
  const page=pagedAutobanReleaseRows();
  const rows=page.rows;
  const xai=isXAIPool();
  document.getElementById('autoban-release-title').textContent=xai?'xAI 429 状态':'管理 429 禁用账号';
  document.getElementById('autoban-release-all').hidden=false;
  document.getElementById('autoban-release-select-page').hidden=false;
  document.getElementById('autoban-release-selected').hidden=false;
  document.getElementById('autoban-release-all').textContent=xai?'解除所有 xAI 429':'解除所有 429';
  document.getElementById('autoban-release-selected').textContent=xai?'解除选中状态':'解除选中';
  const rowKeys=new Set(rows.map(autobanReleaseKey));
  autobanReleaseSelected=new Set([...autobanReleaseSelected].filter(k=>rowKeys.has(k)));
  document.getElementById('autoban-release-summary').textContent='已选 '+autobanReleaseSelected.size+' / 共 '+rows.length+' 个';
  document.getElementById('autoban-release-page-label').textContent=autobanReleasePage+' / '+page.pages;
  document.getElementById('autoban-release-prev').disabled=autobanReleasePage<=1;
  document.getElementById('autoban-release-next').disabled=autobanReleasePage>=page.pages;
  document.getElementById('autoban-release-select-page').disabled=rows.length===0;
  document.getElementById('autoban-release-all').disabled=rows.length===0;
  document.getElementById('autoban-release-selected').disabled=autobanReleaseSelected.size===0;
  if(autobanReleaseBusy)setAuthDeleteButtonsDisabled('autoban-release',true);
  if(!rows.length){
    document.getElementById('autoban-release-list').innerHTML='<div class="invalid-auth-empty">'+tr('当前没有 429 禁用账号。')+'</div>';
    setAutobanReleaseStatus('当前没有 429 禁用账号。','ok');
    return;
  }
  if(xai){
    document.getElementById('autoban-release-list').innerHTML=page.pageRows.map(r=>{
      const key=autobanReleaseKey(r); const title=[firstText(r.window,'-'),firstText(r.reason,'-'),firstText(r.reset_at_text,'-')].join(' · ');
      const checked=autobanReleaseSelected.has(key)?' checked':'';
      return '<div class="invalid-auth-row autoban-release-row" data-key="'+esc(key)+'">'+
        '<label class="invalid-auth-check"><input type="checkbox" data-autoban-release-check="'+esc(key)+'"'+checked+(autobanReleaseBusy?' disabled':'')+'></label>'+
        '<div class="invalid-auth-main"><b title="'+esc(accountName(r))+'">'+esc(accountName(r))+'</b><span>'+esc(firstText(r.auth_file,r.auth_index,r.auth_id,'-'))+'</span></div>'+
        '<div class="invalid-auth-meta"><span>HTTP '+fmt(r.last_status_code||429)+'</span><span>'+esc(firstText(r.observed_at_text,r.banned_at_text,'-'))+'</span></div>'+
        '<div class="invalid-auth-reason" title="'+esc(title)+'"><b>'+esc(xaiStateLabel(r.state))+'</b><span>'+esc(firstText(r.reset_at_text,'自动恢复'))+'</span></div>'+
        '<button class="ghost danger-ghost" type="button" data-autoban-release-one="'+esc(key)+'"'+(autobanReleaseBusy?' disabled':'')+'>解除状态</button></div>';
    }).join('');
    setAutobanReleaseStatus(rows.length+' 个 xAI 429 状态；可手工解除，也会按恢复时间自动解除。','warn');
    return;
  }
  document.getElementById('autoban-release-list').innerHTML=page.pageRows.map(r=>{
    const key=autobanReleaseKey(r);
    const file=fileNameOnly(firstText(r.auth_file,r.auth_id,r.auth_index));
    const checked=autobanReleaseSelected.has(key)?' checked':'';
    const title=[firstText(r.window,'-'),firstText(r.reason,'-'),autobanResetText(r),autobanRemainingText(r)].join(' · ');
    return '<div class="invalid-auth-row autoban-release-row" data-key="'+esc(key)+'">'+
      '<label class="invalid-auth-check"><input type="checkbox" data-autoban-release-check="'+esc(key)+'"'+checked+(autobanReleaseBusy?' disabled':'')+'></label>'+
      '<div class="invalid-auth-main"><b title="'+esc(accountName(r))+'">'+esc(accountName(r))+'</b><span title="'+esc(file||'-')+'">'+esc(file||firstText(r.auth_id,r.source,'-'))+'</span></div>'+
      '<div class="invalid-auth-meta"><span>'+esc(firstText(r.auth_index,'-'))+'</span><span>'+esc(firstText(r.banned_at_text,'-'))+'</span></div>'+
      '<div class="invalid-auth-reason" title="'+esc(title)+'"><b>'+esc(firstText(r.window,'-'))+'</b><span>'+esc(autobanRemainingText(r))+' · '+esc(autobanResetText(r))+'</span></div>'+
      '<button class="ghost danger-ghost" type="button" data-autoban-release-one="'+esc(key)+'"'+(autobanReleaseBusy?' disabled':'')+'>'+esc(tr('解除'))+'</button>'+
    '</div>';
  }).join('');
}
function handleInvalidAuthListClick(e){
  const check=e.target.closest('[data-invalid-check]');
  if(check){
    const key=check.dataset.invalidCheck;
    if(check.checked)invalidAuthSelected.add(key);else invalidAuthSelected.delete(key);
    renderInvalidAuthModal();
    return;
  }
  const login=e.target.closest('[data-invalid-login]');
  if(login){startInvalidAuthOAuth(login.dataset.invalidLogin);return}
  const del=e.target.closest('[data-invalid-delete]');
  if(del){invalidAuthSelected=new Set([del.dataset.invalidDelete]);deleteSelectedInvalidAuths();return}
  const runtimeDisable=e.target.closest('[data-invalid-runtime-disable]');
  if(runtimeDisable){invalidAuthSelected=new Set([runtimeDisable.dataset.invalidRuntimeDisable]);disableSelectedRuntimeInvalidAuths();return}
  const row=e.target.closest('.invalid-auth-row[data-key]');
  if(row&&row.dataset.actionKind!=='legacy'){
    const key=row.dataset.key;
    if(invalidAuthSelected.has(key))invalidAuthSelected.delete(key);else invalidAuthSelected.add(key);
    renderInvalidAuthModal();
  }
}
function handleWorkspaceDeactivatedListClick(e){
  const check=e.target.closest('[data-workspace-check]');
  if(check){
    const key=check.dataset.workspaceCheck;
    if(check.checked)workspaceDeactivatedSelected.add(key);else workspaceDeactivatedSelected.delete(key);
    renderWorkspaceDeactivatedModal();
    return;
  }
  const del=e.target.closest('[data-workspace-delete]');
  if(del){workspaceDeactivatedSelected=new Set([del.dataset.workspaceDelete]);deleteSelectedWorkspaceDeactivatedAuths();return}
  const row=e.target.closest('.workspace-deactivated-row[data-key]');
  if(row&&row.dataset.actionKind!=='legacy'){
    const key=row.dataset.key;
    if(workspaceDeactivatedSelected.has(key))workspaceDeactivatedSelected.delete(key);else workspaceDeactivatedSelected.add(key);
    renderWorkspaceDeactivatedModal();
  }
}
function handleAutobanReleaseListClick(e){
  const check=e.target.closest('[data-autoban-release-check]');
  if(check){
    const key=check.dataset.autobanReleaseCheck;
    if(check.checked)autobanReleaseSelected.add(key);else autobanReleaseSelected.delete(key);
    renderAutobanReleaseModal();
    return;
  }
  const one=e.target.closest('[data-autoban-release-one]');
  if(one){autobanReleaseSelected=new Set([one.dataset.autobanReleaseOne]);releaseSelectedAutobans();return}
  const row=e.target.closest('.autoban-release-row[data-key]');
  if(row){
    const key=row.dataset.key;
    if(autobanReleaseSelected.has(key))autobanReleaseSelected.delete(key);else autobanReleaseSelected.add(key);
    renderAutobanReleaseModal();
  }
}
function selectedInvalidAuthRows(){
  const selected=invalidAuthSelected;
  return invalidAuthRows().filter(r=>invalidAuthActionable(r)&&selected.has(invalidAuthKey(r)));
}
function selectedWorkspaceDeactivatedRows(){
  const selected=workspaceDeactivatedSelected;
  return workspaceDeactivatedRows().filter(r=>(!isXAIPool()||xaiStateActionable(r))&&selected.has(workspaceDeactivatedKey(r)));
}
function selectedAutobanReleaseRows(){
  const selected=autobanReleaseSelected;
  return autobanReleaseRows().filter(r=>selected.has(autobanReleaseKey(r)));
}
function selectCurrentInvalidAuthPage(){
  const page=pagedInvalidAuthRows();
  page.pageRows.filter(invalidAuthActionable).forEach(r=>invalidAuthSelected.add(invalidAuthKey(r)));
  renderInvalidAuthModal();
  setInvalidAuthStatus('已全选当前页 401 账号。','ok');
}
function selectCurrentWorkspaceDeactivatedPage(){
  const page=pagedWorkspaceDeactivatedRows();
  page.pageRows.filter(r=>!isXAIPool()||xaiStateActionable(r)).forEach(r=>workspaceDeactivatedSelected.add(workspaceDeactivatedKey(r)));
  renderWorkspaceDeactivatedModal();
  setWorkspaceDeactivatedStatus(isXAIPool()?'已全选当前页 xAI 权限拒绝账号。':'已全选当前页 402 账号。','ok');
}
function selectCurrentAutobanReleasePage(){
  const page=pagedAutobanReleaseRows();
  page.pageRows.forEach(r=>autobanReleaseSelected.add(autobanReleaseKey(r)));
  renderAutobanReleaseModal();
  setAutobanReleaseStatus('已全选当前页 429 账号。','ok');
}
function deleteAllInvalidAuths(){
  if(isXAIPool())return manageXAIStateRows(invalidAuthRows(),'invalid-auth','确认处理所有 xAI 401 账号？物理 JSON 会删除，运行时凭据只在本次运行禁用。','正在处理所有 xAI 401 账号...');
  deleteInvalidAuthRows(null,'确认处理所有 401 账号？文件型会删除 JSON，运行时凭据只在本次运行禁用。','正在处理所有 401 账号...',true);
}
function deleteAllWorkspaceDeactivatedAuths(){
  if(isXAIPool())return manageXAIStateRows(workspaceDeactivatedRows(),'workspace-deactivated','确认处理所有 xAI 权限拒绝账号？物理 JSON 会删除，运行时凭据只在本次运行禁用。','正在处理 xAI 权限拒绝账号...');
  deleteWorkspaceDeactivatedRows(workspaceDeactivatedRows(),'确认删除所有 402 认证文件？','正在删除所有 402 认证文件...');
}
function releaseAllAutobans(){
  if(isXAIPool())return releaseXAIStateRows(autobanReleaseRows(),'确认解除所有 xAI 429 状态？账号认证文件会保留。','正在解除所有 xAI 429 状态...');
  releaseAutobanRows(autobanReleaseRows(),'确认解除所有 429 禁用账号？','正在解除所有 429 禁用账号...','all429');
}
async function deleteSelectedInvalidAuths(){
  if(isXAIPool())return manageXAIStateRows(selectedInvalidAuthRows(),'invalid-auth','确认处理选中的 xAI 401 账号？物理 JSON 会删除，运行时凭据只在本次运行禁用。','正在处理选中的 xAI 401 账号...');
  return deleteInvalidAuthRows(selectedInvalidAuthRows(),'确认处理选中的 401 账号？文件型会删除 JSON，运行时凭据只在本次运行禁用。','正在处理选中的 401 账号...');
}
async function disableSelectedRuntimeInvalidAuths(){
  const rows=selectedInvalidAuthRows().filter(r=>invalidAuthActionKind(r)==='runtime_only');
  if(isXAIPool())return manageXAIStateRows(rows,'invalid-auth','确认将选中的 xAI 运行时凭据在本次运行中禁用？','正在禁用 xAI 运行时凭据...');
  return deleteInvalidAuthRows(rows,'确认将选中的运行时凭据在本次运行中禁用？重启或凭据来源重新连接后可能再次出现。','正在禁用运行时凭据...');
}
async function deleteSelectedWorkspaceDeactivatedAuths(){
  if(isXAIPool())return manageXAIStateRows(selectedWorkspaceDeactivatedRows(),'workspace-deactivated','确认处理选中的 xAI 权限拒绝账号？','正在处理选中的 xAI 权限拒绝账号...');
  return deleteWorkspaceDeactivatedRows(selectedWorkspaceDeactivatedRows(),'确认删除选中的 402 认证文件？','正在删除选中的 402 认证文件...');
}
async function releaseSelectedAutobans(){
  if(isXAIPool())return releaseXAIStateRows(selectedAutobanReleaseRows(),'确认解除选中的 xAI 429 状态？账号认证文件会保留。','正在解除选中的 xAI 429 状态...');
  return releaseAutobanRows(selectedAutobanReleaseRows(),'确认解除选中的 429 禁用账号？','正在解除选中的 429 禁用账号...','selected');
}
function xaiManagementContext(prefix){
  if(prefix==='invalid-auth')return {rows:invalidAuthRows,status:invalidAuthStatusEl,setStatus:setInvalidAuthStatus,render:renderInvalidAuthModal,clear:()=>invalidAuthSelected.clear()};
  return {rows:workspaceDeactivatedRows,status:workspaceDeactivatedStatusEl,setStatus:setWorkspaceDeactivatedStatus,render:renderWorkspaceDeactivatedModal,clear:()=>workspaceDeactivatedSelected.clear()};
}
async function manageXAIStateRows(rows,prefix,confirmText,runningText){
  const key=managementKey();
  const ctx=xaiManagementContext(prefix);
  if(!key){showFallbackKeyInput();ctx.setStatus('请在页面顶部填写 CPA 管理密钥后重试。','warn');return}
  const requested=new Set((rows||[]).map(xaiStateKey).filter(Boolean));
  if(!requested.size){ctx.setStatus('没有可处理的 xAI 状态。','warn');return}
  let finalStatus=''; let finalTone='';
  setAuthDeleteBusy(prefix,true);
  setAuthDeleteProgress(ctx.status,'正在刷新并核对 xAI 账号...','',8);
  try{
    const fresh=await load(true,true,{keepExisting:true,abortPrevious:true});
    if(!fresh)throw new Error('刷新 xAI 账号失败，未执行任何处理。');
    const current=ctx.rows();
    const targeted=current.filter(r=>requested.has(xaiStateKey(r)));
    const alreadyGone=[...requested].filter(k=>!current.some(r=>xaiStateKey(r)===k)).length;
    const unprocessable=targeted.filter(r=>!xaiStateActionable(r)).length;
    const frozen=Object.freeze(targeted.filter(xaiStateActionable).map(r=>Object.freeze(Object.assign({},r))));
    if(!frozen.length){
      ctx.clear();
      const empty={deleted:0,absent:0,replacement:0,runtimeDisabled:0,alreadyResolved:alreadyGone,unprocessable:unprocessable,failed:0};
      finalStatus=formatInvalidAuthResult(empty); finalTone=unprocessable?'warn':'ok'; return;
    }
    if(!confirm(tr(confirmText))){finalStatus='已取消处理，未修改 xAI 认证。';return}
    setAuthDeleteProgress(ctx.status,runningText,'',22);
    const fileRows=frozen.filter(r=>xaiStateActionKind(r)==='file');
    const runtimeRows=frozen.filter(r=>xaiStateActionKind(r)==='runtime_only');
    const outcomes=(await processInvalidAuthFileRows(fileRows,key,'xai')).concat(await processRuntimeInvalidAuthRows(runtimeRows,key));
    const resolvable=outcomes.filter(r=>r.action&&r.outcome!=='failed');
    setAuthDeleteProgress(ctx.status,'正在同步解除 xAI 状态...','',68);
    const resolved=await resolveXAIStateOutcomes(resolvable,key);
    const result=summarizeXAIStateResults(outcomes,resolved,alreadyGone);
    result.unprocessable=unprocessable;
    const deletedNames=outcomes.filter(o=>o.outcome==='deleted'||o.outcome==='absent').map(o=>invalidAuthFileName(o.row)).filter(Boolean);
    removeAuthFilesFromCurrentData(deletedNames);
    removeXAIStatesFromCurrentData(resolvable.map(o=>o.row));
    ctx.clear();
    setAuthDeleteProgress(ctx.status,'处理完成，正在刷新统计...','ok',86);
    const refreshed=await load(true,true,{keepExisting:true,abortPrevious:true});
    finalStatus=formatInvalidAuthResult(result)+(refreshed?'':' 统计刷新失败，请手动刷新。');
    finalTone=result.failed||result.unprocessable||!refreshed?'warn':'ok';
  }catch(e){finalStatus='处理失败：'+e.message;finalTone='bad'}
  finally{
    setAuthDeleteBusy(prefix,false);ctx.render();if(finalStatus)ctx.setStatus(finalStatus,finalTone);
  }
}
async function resolveXAIStateOutcomes(outcomes,key){
  if(!outcomes.length)return new Map();
  const items=outcomes.map(item=>({state_key:xaiStateKey(item.row),expected_state:firstText(item.row.state),action:item.action}));
  const res=await fetch(managementXAIStateResolveApi,{method:'POST',headers:{Authorization:'Bearer '+key,'Content-Type':'application/json',Accept:'application/json'},body:JSON.stringify({items:items})});
  const body=await readResponseBody(res);
  if(res.status===401)rejectManagementKey(key);
  if(!res.ok)throw new Error('同步 xAI 状态失败：HTTP '+res.status+' '+body);
  const parsed=parseJSONBody(body);
  return new Map((parsed.items||[]).map(item=>[String(firstText(item&&item.state_key)).toLowerCase(),item]));
}
function summarizeXAIStateResults(outcomes,resolved,alreadyGone){
  const result={deleted:0,absent:0,replacement:0,runtimeDisabled:0,alreadyResolved:Number(alreadyGone||0),unprocessable:0,failed:0,failureMessages:[]};
  outcomes.forEach(item=>{
    if(item.outcome==='failed'){result.failed++;if(item.message)result.failureMessages.push(item.message);return}
    const response=resolved.get(String(xaiStateKey(item.row)).toLowerCase());
    const status=firstText(response&&response.status,'failed');
    if(status==='already_resolved'){result.alreadyResolved++;return}
    if(status==='replacement_kept'){result.replacement++;return}
    if(status!=='resolved'){result.failed++;result.failureMessages.push(firstText(response&&response.error,response&&response.message,'插件状态同步失败'));return}
    if(item.outcome==='deleted')result.deleted++;
    else if(item.outcome==='absent')result.absent++;
    else if(item.outcome==='replacement_candidate')result.replacement++;
    else if(item.outcome==='runtime_disabled')result.runtimeDisabled++;
    else if(item.outcome==='runtime_absent')result.alreadyResolved++;
    else result.failed++;
  });
  return result;
}
async function releaseXAIStateRows(rows,confirmText,runningText){
  const key=managementKey();
  if(!key){showFallbackKeyInput();setAutobanReleaseStatus('请在页面顶部填写 CPA 管理密钥后重试。','warn');return}
  const requested=new Set((rows||[]).map(xaiStateKey).filter(Boolean));
  if(!requested.size){setAutobanReleaseStatus('没有可解除的 xAI 429 状态。','warn');return}
  if(!confirm(tr(confirmText)))return;
  let finalStatus='';let finalTone='';
  setAuthDeleteBusy('autoban-release',true);
  setAuthDeleteProgress(autobanReleaseStatusEl,runningText,'',18);
  try{
    const fresh=await load(true,true,{keepExisting:true,abortPrevious:true});
    if(!fresh)throw new Error('刷新 xAI 429 状态失败。');
    const current=autobanReleaseRows().filter(r=>requested.has(xaiStateKey(r)));
    if(!current.length){autobanReleaseSelected.clear();finalStatus='所选 xAI 429 状态已经解除。';finalTone='ok';return}
    const outcomes=current.map(row=>({row:row,action:'manual_release',outcome:'released'}));
    const resolved=await resolveXAIStateOutcomes(outcomes,key);
    let released=0,already=0,failed=0;
    current.forEach(row=>{const status=firstText(resolved.get(String(xaiStateKey(row)).toLowerCase())?.status,'failed');if(status==='resolved')released++;else if(status==='already_resolved')already++;else failed++});
    removeXAIStatesFromCurrentData(current);autobanReleaseSelected.clear();
    const refreshed=await load(true,true,{keepExisting:true,abortPrevious:true});
    finalStatus='解除完成：已解除 '+released+'，已经解除 '+already+'，失败 '+failed+'。'+(refreshed?'':' 统计刷新失败，请手动刷新。');finalTone=failed||!refreshed?'warn':'ok';
  }catch(e){finalStatus='解除失败：'+e.message;finalTone='bad'}
  finally{setAuthDeleteBusy('autoban-release',false);renderAutobanReleaseModal();if(finalStatus)setAutobanReleaseStatus(finalStatus,finalTone)}
}
async function deleteInvalidAuthRows(rows,confirmText,runningText,selectAll=false){
  const key=managementKey();
  if(!key){missingInvalidAuthKey();return}
  let finalStatus='';
  let finalTone='';
  setAuthDeleteBusy('invalid-auth',true);
  setAuthDeleteProgress(invalidAuthStatusEl,'正在刷新并核对 401 账号...','',8);
  try{
    const requestedKeys=new Set((rows||[]).map(invalidAuthKey));
    const fresh=await load(true,true,{keepExisting:true,abortPrevious:true});
    if(!fresh)throw new Error('刷新 401 账号失败，未执行任何处理。');
    const current=invalidAuthRows();
	const targeted=selectAll?current:current.filter(r=>requestedKeys.has(invalidAuthKey(r)));
	const unprocessable=targeted.filter(r=>!invalidAuthActionable(r)).length;
	const selected=targeted.filter(invalidAuthActionable);
    const alreadyGone=selectAll?0:[...requestedKeys].filter(k=>!current.some(r=>invalidAuthKey(r)===k)).length;
    const frozen=Object.freeze(selected.map(r=>Object.freeze(Object.assign({},r))));
    if(!frozen.length){
      invalidAuthSelected.clear();
		const emptyResult={deleted:0,absent:0,replacement:0,runtimeDisabled:0,alreadyResolved:alreadyGone,unprocessable:unprocessable,failed:0};
		finalStatus=formatInvalidAuthResult(emptyResult);
		finalTone=unprocessable?'warn':'ok';
      return;
    }
    if(!confirm(tr(confirmText))){finalStatus='已取消处理，未修改认证文件。';return}
    setAuthDeleteProgress(invalidAuthStatusEl,runningText,'',22);
    const fileRows=frozen.filter(r=>invalidAuthActionKind(r)==='file');
    const runtimeRows=frozen.filter(r=>invalidAuthActionKind(r)==='runtime_only');
    const fileOutcomes=await processInvalidAuthFileRows(fileRows,key);
    setAuthDeleteProgress(invalidAuthStatusEl,runningText,'',48);
    const runtimeOutcomes=await processRuntimeInvalidAuthRows(runtimeRows,key);
    const outcomes=fileOutcomes.concat(runtimeOutcomes);
    const resolvable=outcomes.filter(r=>r.action&&r.outcome!=='failed');
    setAuthDeleteProgress(invalidAuthStatusEl,'正在同步解除插件 401 状态...','',68);
    const resolved=await resolveInvalidAuthRows(resolvable,key);
    const result=summarizeInvalidAuthResults(outcomes,resolved,alreadyGone);
	result.unprocessable=unprocessable;
    invalidAuthSelected.clear();
    setAuthDeleteProgress(invalidAuthStatusEl,'处理完成，正在刷新统计...','ok',86);
    const refreshed=await load(true,true,{keepExisting:true,abortPrevious:true});
    finalStatus=formatInvalidAuthResult(result)+(refreshed?'':' 统计刷新失败，请手动刷新。');
	finalTone=result.failed||result.unprocessable||!refreshed?'warn':'ok';
  }catch(e){
    finalStatus='处理失败：'+e.message;
    finalTone='bad';
  }finally{
    if(invalidAuthDeleting)setAuthDeleteBusy('invalid-auth',false);
    renderInvalidAuthModal();
    if(finalStatus)setInvalidAuthStatus(finalStatus,finalTone);
  }
}
async function processInvalidAuthFileRows(rows,key,provider='codex'){
  if(!rows.length)return [];
  let liveFiles=[];
  try{liveFiles=await fetchAuthFilesForBatch(key,provider)}catch(e){throw new Error('核对认证文件失败：'+e.message)}
  const liveByName=new Map(liveFiles.map(f=>[fileNameOnly(f.name),f]));
  const outcomes=[];
  const deletable=[];
  rows.forEach(row=>{
    const file=invalidAuthFileName(row);
    const live=liveByName.get(file);
    if(!live){outcomes.push({row:row,action:'file_absent',outcome:'absent'});return}
    if(invalidAuthFileIdentityChanged(row,live)||invalidAuthFileWasReplaced(row,live)){outcomes.push({row:row,action:'file_deleted',outcome:'replacement_candidate'});return}
    deletable.push(row);
  });
  if(!deletable.length)return outcomes;
  const names=[...new Set(deletable.map(invalidAuthFileName))];
  const byName=await deleteAuthFilesInBatches(names,key);
  deletable.forEach(row=>{
    const result=byName.get(invalidAuthFileName(row))||{outcome:'failed',message:'删除结果缺少该文件'};
    outcomes.push({row:row,action:result.outcome==='deleted'?'file_deleted':result.outcome==='absent'?'file_absent':'',outcome:result.outcome,message:result.message||''});
  });
  return outcomes;
}
function invalidAuthFileIdentityChanged(row,live){
	const recordedID=stableAuthIdentityValue(row&&row.auth_id);
	const liveID=stableAuthIdentityValue(live&&live.id);
	if(recordedID&&liveID&&!/\.json$/i.test(fileNameOnly(row&&row.auth_id))&&recordedID!==liveID)return true;
	const recordedIndex=stableAuthIdentityValue(row&&row.auth_index);
	const liveIndex=stableAuthIdentityValue(live&&live.auth_index);
	return !!recordedIndex&&!!liveIndex&&recordedIndex!==liveIndex;
}
function invalidAuthFileWasReplaced(row,live){
  const recorded=Number(row&&row.auth_file_mtime||0);
  if(!recorded)return false;
  const recordedSeconds=Math.floor(recorded>1e12?recorded/1000:recorded);
  const liveMs=authFileTimestamp(live);
	return liveMs>0&&Math.floor(liveMs/1000)>recordedSeconds;
}
function parseInvalidAuthFileDeleteOutcomes(res,body,names){
  const out=new Map();
  const parsed=parseJSONBody(body);
  if(res&&res.status===207){
    const deleted=new Set((parsed.files||[]).map(fileNameOnly));
    deleted.forEach(name=>out.set(name,{outcome:'deleted'}));
    (parsed.failed||[]).forEach(item=>{
      const name=fileNameOnly(item&&item.name);
      const message=firstText(item&&item.error,'删除失败');
      const absent=/auth[_ ]?file not found|not found/i.test(message);
      if(name)out.set(name,{outcome:absent?'absent':'failed',message:message});
    });
    names.forEach(name=>{if(!out.has(name))out.set(name,{outcome:'failed',message:'HTTP 207 未返回该文件结果'})});
    return out;
  }
  if(res&&res.ok){names.forEach(name=>out.set(name,{outcome:'deleted'}));return out}
  if(res&&res.status===404&&authFileDeleteAlreadyApplied(res,body)){names.forEach(name=>out.set(name,{outcome:'absent'}));return out}
  names.forEach(name=>out.set(name,{outcome:'failed',message:'HTTP '+(res&&res.status||0)+' '+body}));
  return out;
}
const authFileDeleteBatchSize=25;
function authFileDeleteURL(names){
  const query=(names||[]).map(name=>'name='+encodeURIComponent(name)).join('&');
  return managementAuthFilesApi+(query?'?'+query:'');
}
async function deleteAuthFilesInBatches(names,key){
  const unique=[...new Set((names||[]).map(fileNameOnly).filter(Boolean))];
  const out=new Map();
  for(let offset=0;offset<unique.length;offset+=authFileDeleteBatchSize){
    const batch=unique.slice(offset,offset+authFileDeleteBatchSize);
    try{
      const res=await fetch(authFileDeleteURL(batch),{method:'DELETE',headers:{Authorization:'Bearer '+key,Accept:'application/json'}});
      const body=await readResponseBody(res);
      if(res.status===401)rejectManagementKey(key);
      parseInvalidAuthFileDeleteOutcomes(res,body,batch).forEach((value,name)=>out.set(name,value));
      if(res.status===401){
        unique.slice(offset+batch.length).forEach(name=>out.set(name,{outcome:'failed',message:'HTTP 401 管理密钥无效'}));
        break;
      }
    }catch(e){
      batch.forEach(name=>out.set(name,{outcome:'failed',message:firstText(e&&e.message,'删除请求失败')}));
    }
  }
  return out;
}
async function processRuntimeInvalidAuthRows(rows,key){
  const outcomes=[];
  for(const row of rows){
    const name=firstText(row.auth_id,row.auth_index);
    if(!name){outcomes.push({row:row,action:'',outcome:'failed',message:'运行时凭据缺少稳定 auth_id'});continue}
    try{
      const res=await fetch(managementAuthFileStatusApi,{method:'PATCH',headers:{Authorization:'Bearer '+key,'Content-Type':'application/json',Accept:'application/json'},body:JSON.stringify({name:name,disabled:true})});
      const body=await readResponseBody(res);
      if(res.status===401)rejectManagementKey(key);
      if(res.ok){outcomes.push({row:row,action:'runtime_disabled',outcome:'runtime_disabled'});continue}
      if(res.status===404){outcomes.push({row:row,action:'runtime_disabled',outcome:'runtime_absent'});continue}
      outcomes.push({row:row,action:'',outcome:'failed',message:'HTTP '+res.status+' '+body});
    }catch(e){outcomes.push({row:row,action:'',outcome:'failed',message:e.message})}
  }
  return outcomes;
}
async function resolveInvalidAuthRows(outcomes,key){
  if(!outcomes.length)return new Map();
  const items=outcomes.map(item=>({auth_id:invalidAuthResolveID(item.row),action:item.action}));
  const res=await fetch(managementInvalidAuthResolveApi,{method:'POST',headers:{Authorization:'Bearer '+key,'Content-Type':'application/json',Accept:'application/json'},body:JSON.stringify({items:items})});
  const body=await readResponseBody(res);
  if(res.status===401)rejectManagementKey(key);
  if(!res.ok)throw new Error('同步 401 状态失败：HTTP '+res.status+' '+body);
  const parsed=parseJSONBody(body);
  return new Map((parsed.items||[]).map(item=>[firstText(item&&item.auth_id),item]));
}
function summarizeInvalidAuthResults(outcomes,resolved,alreadyGone){
	const result={deleted:0,absent:0,replacement:0,runtimeDisabled:0,alreadyResolved:Number(alreadyGone||0),unprocessable:0,failed:0,failureMessages:[]};
  outcomes.forEach(item=>{
    if(item.outcome==='failed'){result.failed++;if(item.message)result.failureMessages.push(item.message);return}
    const response=resolved.get(invalidAuthResolveID(item.row));
    const status=firstText(response&&response.status,'failed');
    if(status==='already_resolved'){result.alreadyResolved++;return}
    if(status==='replacement_kept'){result.replacement++;return}
    if(status!=='resolved'){result.failed++;result.failureMessages.push(firstText(response&&response.error,response&&response.message,'插件状态同步失败'));return}
    if(item.outcome==='deleted')result.deleted++;
    else if(item.outcome==='absent')result.absent++;
    else if(item.outcome==='replacement_candidate')result.replacement++;
    else if(item.outcome==='runtime_disabled')result.runtimeDisabled++;
    else if(item.outcome==='runtime_absent')result.alreadyResolved++;
    else result.failed++;
  });
  return result;
}
function formatInvalidAuthResult(result){
	const messages=[...new Set((result.failureMessages||[]).map(v=>String(v||'').trim()).filter(Boolean))];
	const detail=messages.length?' 失败原因：'+messages.slice(0,3).join('；')+(messages.length>3?'；另有 '+(messages.length-3)+' 类错误':'')+'。':'';
	return '处理完成：已删除 '+result.deleted+'，原本不存在 '+result.absent+'，替换文件已保留 '+result.replacement+'，临时禁用 '+result.runtimeDisabled+'，已经解除 '+result.alreadyResolved+'，不可处理 '+Number(result.unprocessable||0)+'，失败 '+result.failed+'。'+detail;
}
async function deleteWorkspaceDeactivatedRows(rows,confirmText,runningText){
  const names=[...new Set(rows.map(workspaceDeactivatedFileName).filter(Boolean))];
  if(!names.length){setWorkspaceDeactivatedStatus('没有可删除的认证文件。','warn');return}
  const key=managementKey();
  if(!key){showFallbackKeyInput();setWorkspaceDeactivatedStatus('请在页面顶部填写 CPA 管理密钥后重试。','warn');return}
  if(!confirm(tr(confirmText))){return}
  setAuthDeleteBusy('workspace-deactivated',true);
  setAuthDeleteProgress(workspaceDeactivatedStatusEl,runningText,'',18);
  try{
    const outcomes=await deleteAuthFilesInBatches(names,key);
    const deleted=names.filter(name=>outcomes.get(name)?.outcome==='deleted'||outcomes.get(name)?.outcome==='absent');
    const failed=names.map(name=>outcomes.get(name)).filter(item=>!item||item.outcome==='failed');
    removeAuthFilesFromCurrentData(deleted);
    if(failed.length)throw new Error([...new Set(failed.map(item=>firstText(item&&item.message,'删除结果缺少该文件')))].slice(0,3).join('；'));
    setAuthDeleteProgress(workspaceDeactivatedStatusEl,'删除成功，正在刷新统计...','ok',72);
    workspaceDeactivatedSelected.clear();
    removeAuthFilesFromCurrentData(deleted);
    renderWorkspaceDeactivatedModal();
    await load(true,true);
    setAuthDeleteBusy('workspace-deactivated',false);
    renderWorkspaceDeactivatedModal();
    setWorkspaceDeactivatedStatus('删除成功，统计已刷新。','ok');
  }catch(e){
    setAuthDeleteBusy('workspace-deactivated',false);
    renderWorkspaceDeactivatedModal();
    setWorkspaceDeactivatedStatus('删除失败：'+e.message,'bad');
  }finally{
    if(workspaceDeactivatedDeleting)setAuthDeleteBusy('workspace-deactivated',false);
  }
}
async function releaseAutobanRows(rows,confirmText,runningText,scope){
  rows=(rows||[]).filter(is429Autoban);
  if(!rows.length){setAutobanReleaseStatus('没有可解除的 429 禁用账号。','warn');return}
  const key=managementKey();
  if(!key){showFallbackKeyInput();setAutobanReleaseStatus('请在页面顶部填写 CPA 管理密钥后重试。','warn');return}
  if(!confirm(tr(confirmText))){return}
  setAuthDeleteBusy('autoban-release',true);
  setAuthDeleteProgress(autobanReleaseStatusEl,runningText,'',18);
  try{
    const body=scope==='all429'?{scope:'all429'}:{scope:'selected',items:rows.map(r=>({auth_id:firstText(r.auth_id),auth_index:firstText(r.auth_index),source:firstText(r.source),auth_file:firstText(r.auth_file)}))};
    const res=await fetch(managementAutobanReleaseApi,{method:'POST',headers:{Authorization:'Bearer '+key,'Content-Type':'application/json',Accept:'application/json'},body:JSON.stringify(body)});
    const response=await readResponseBody(res);
    if(!res.ok){
      if(res.status===401)rejectManagementKey(key);
      throw new Error('HTTP '+res.status+' '+response);
    }
    let parsed={};
    try{parsed=JSON.parse(response||'{}')}catch(e){}
    setAuthDeleteProgress(autobanReleaseStatusEl,'解除成功，正在刷新统计...','ok',72);
    autobanReleaseSelected.clear();
    removeAutobansFromCurrentData(rows);
    renderAutobanReleaseModal();
    await load(true,true);
    setAuthDeleteBusy('autoban-release',false);
    renderAutobanReleaseModal();
    setAutobanReleaseStatus('解除成功：'+fmt(parsed.released||0)+' 个，跳过 '+fmt(parsed.skipped||0)+' 个，未找到 '+fmt(parsed.not_found||0)+' 个。','ok');
  }catch(e){
    setAuthDeleteBusy('autoban-release',false);
    renderAutobanReleaseModal();
    setAutobanReleaseStatus('解除失败：'+e.message,'bad');
  }finally{
    if(autobanReleaseBusy)setAuthDeleteBusy('autoban-release',false);
  }
}
async function handleInvalidAuthOAuthLinkClick(e){
  const copy=e.target.closest('[data-oauth-copy]');
  if(!copy)return;
  e.preventDefault();
  const url=copy.dataset.oauthCopy||'';
  if(!url)return;
  try{
    await copyText(url);
    setInvalidAuthStatus('授权链接已复制。','ok');
  }catch(err){
    setInvalidAuthStatus('复制失败，请右键复制链接。','warn');
  }
}
async function copyText(text){
  if(navigator.clipboard&&window.isSecureContext){
    await navigator.clipboard.writeText(text);
    return;
  }
  const ta=document.createElement('textarea');
  ta.value=text;
  ta.style.position='fixed';
  ta.style.left='-9999px';
  document.body.appendChild(ta);
  ta.focus();
  ta.select();
  const ok=document.execCommand('copy');
  document.body.removeChild(ta);
  if(!ok)throw new Error('copy failed');
}
function shortOAuthUrl(url){
  try{
    const u=new URL(url);
    return u.hostname+u.pathname;
  }catch(e){
    return 'Codex OAuth 链接';
  }
}
async function startInvalidAuthOAuth(key){
  const row=invalidAuthRows().find(r=>invalidAuthKey(r)===key);
  if(!row){setInvalidAuthStatus('未找到这个 401 账号。','warn');return}
  const management=managementKey();
  if(!management){missingInvalidAuthKey();return}
  const oldFile=invalidAuthFileName(row);
  const oldEmail=normalizeEmail(firstText(row.email,row.source));
  const startedAt=Date.now();
  invalidAuthOAuthKey=key;
  invalidAuthOAuthUrlEl.hidden=true;
  renderInvalidAuthModal();
  try{
    const before=await fetchAuthFilesForBatch(management);
    setInvalidAuthStatus('正在启动 Codex OAuth 登录...','');
    const res=await fetch(managementCodexAuthUrlApi+'?is_webui=true',{headers:{Authorization:'Bearer '+management,Accept:'application/json'}});
    const body=await readResponseBody(res);
    if(!res.ok){
      if(res.status===401)rejectManagementKey(management);
      throw new Error('HTTP '+res.status+' '+body);
    }
    const payload=parseJSONBody(body);
    if(!payload.url||!payload.state)throw new Error('OAuth 启动响应缺少 url 或 state');
    invalidAuthOAuthUrlEl.hidden=false;
    invalidAuthOAuthUrlEl.innerHTML='<div class="oauth-link-row"><span>'+tr('授权链接：')+'</span><a class="oauth-open-link" href="'+esc(payload.url)+'" target="_blank" rel="noopener noreferrer">'+esc(tr('打开登录页'))+'</a><button class="ghost oauth-copy-link" type="button" data-oauth-copy="'+esc(payload.url)+'" title="'+esc(payload.url)+'">'+esc(tr('复制授权链接'))+'</button><code title="'+esc(payload.url)+'">'+esc(shortOAuthUrl(payload.url))+'</code></div>';
    window.open(payload.url,'_blank','noopener,noreferrer');
    setInvalidAuthStatus('已打开 Codex OAuth，等待登录完成...','');
    pollInvalidAuthOAuth(management,payload.state,row,before,startedAt,oldFile,oldEmail);
  }catch(e){
    invalidAuthOAuthKey='';
    renderInvalidAuthModal();
    setInvalidAuthStatus('OAuth 启动失败：'+e.message,'bad');
  }
}
function pollInvalidAuthOAuth(management,state,row,before,startedAt,oldFile,oldEmail){
  if(invalidAuthOAuthTimer)clearInterval(invalidAuthOAuthTimer);
  const deadline=Date.now()+5*60*1000;
  invalidAuthOAuthTimer=setInterval(async()=>{
    try{
      if(Date.now()>deadline)throw new Error('OAuth 等待超时');
      const res=await fetch(managementAuthStatusApi+'?state='+encodeURIComponent(state),{headers:{Authorization:'Bearer '+management,Accept:'application/json'}});
      const body=await readResponseBody(res);
      if(!res.ok){
        if(res.status===401)rejectManagementKey(management);
        throw new Error('HTTP '+res.status+' '+body);
      }
      const data=parseJSONBody(body);
      if(data.status==='wait')return;
      clearInterval(invalidAuthOAuthTimer); invalidAuthOAuthTimer=null; invalidAuthOAuthKey='';
      if(data.status==='error')throw new Error(data.error||'OAuth 失败');
      await handleInvalidAuthOAuthSuccess(management,row,before,startedAt,oldFile,oldEmail);
    }catch(e){
      if(invalidAuthOAuthTimer){clearInterval(invalidAuthOAuthTimer);invalidAuthOAuthTimer=null}
      invalidAuthOAuthKey='';
      renderInvalidAuthModal();
      setInvalidAuthStatus('OAuth 登录失败：'+e.message,'bad');
    }
  },3000);
}
async function handleInvalidAuthOAuthSuccess(management,row,before,startedAt,oldFile,oldEmail){
  const after=await fetchAuthFilesForBatch(management);
  const match=findNewAuthForEmail(before,after,oldEmail,oldFile,startedAt);
  await load();
  renderInvalidAuthModal();
  if(match&&fileNameOnly(match.name)===oldFile){
    setInvalidAuthStatus('OAuth 成功：同名认证文件已更新，401 状态会随刷新解除。','ok');
    return;
  }
  if(match&&oldFile){
    const ok=confirm(tr('已找到相同邮箱的新认证文件，是否删除旧的 401 文件？')+'\\n'+oldFile+' -> '+fileNameOnly(match.name));
    if(ok){
      invalidAuthSelected=new Set([invalidAuthKey(row)]);
      await deleteSelectedInvalidAuths();
      return;
    }
    setInvalidAuthStatus('OAuth 成功：已找到同邮箱新文件，旧文件未删除。','ok');
    return;
  }
  setInvalidAuthStatus('OAuth 成功，但没有找到相同邮箱的新文件；不会删除旧认证文件。','warn');
}
function findNewAuthForEmail(before,after,email,oldFile,startedAt){
  if(!email)return null;
  const beforeMap=new Map((before||[]).map(f=>[fileNameOnly(f.name),authFileTimestamp(f)]));
  const candidates=(after||[]).filter(f=>normalizeEmail(f.email)===email);
  return candidates.find(f=>{
    const name=fileNameOnly(f.name);
    const ts=authFileTimestamp(f);
    return name===oldFile || !beforeMap.has(name) || ts>=startedAt-5000 || ts>(beforeMap.get(name)||0);
  })||null;
}
function authFileTimestamp(f){
  const value=firstText(f&&f.modified,f&&f.modtime,f&&f.created_at,f&&f.updated_at,0);
  const n=Number(value);
  if(Number.isFinite(n)&&n>0)return n>1e12?n:n*1000;
  const parsed=Date.parse(value);
  return Number.isFinite(parsed)?parsed:0;
}
function parseJSONBody(body){try{return JSON.parse(body||'{}')}catch(e){return {}}}
async function readResponseBody(res){const text=await res.text();return text}
function authFileDeleteAlreadyApplied(res,body){
  const text=String(body||'').toLowerCase();
  return !!res&&res.status===404&&(text.includes('auth file not found')||text.includes('auth_file_not_found'));
}
function setAuthImportStatus(text,tone){
  authImportStatusEl.textContent=tr(text);
  authImportStatusEl.classList.remove('ok','warn','bad');
  if(tone)authImportStatusEl.classList.add(tone);
}
async function readAuthImportFiles(e){
  resetImportRetry();
  const files=Array.from((e.target&&e.target.files)||[]);
  if(!files.length)return;
  setAuthImportStatus('正在读取 '+files.length+' 个文件...','');
  const parts=[];
  for(const file of files){
    try{parts.push('=== '+file.name+' ===\n'+await file.text())}catch(err){parts.push('=== '+file.name+' 读取失败 ===')}
  }
  authImportTextEl.value=[authImportTextEl.value.trim(),parts.join('\n')].filter(Boolean).join('\n');
  setAuthImportStatus('已读取 '+files.length+' 个文件，可以识别预览。','ok');
}
function authImportKey(){
  const key=managementKey();
  if(!key){showFallbackKeyInput();setAuthImportStatus('请在页面顶部填写 CPA 管理密钥后重试。','warn');return ''}
  safeStorageSet(safeSessionStorage(),'cpa_token_usage_key',key);
  return key;
}
function setAuthImportBusy(busy){
  document.getElementById('auth-import-retry').disabled=busy;
  authImportTextEl.readOnly=busy;
  document.getElementById('auth-import-preview').disabled=busy;
  document.getElementById('auth-import-commit').disabled=busy;
  document.getElementById('auth-import-clear').disabled=busy;
  document.getElementById('auth-import-files').disabled=busy;
}
async function requestAuthImport(url,onlyIndexes){
  const text=authImportTextEl.value.trim();
  if(!text){setAuthImportStatus('请先粘贴或选择账号文件。','warn');return null}
  const key=authImportKey();if(!key)return null;
  const res=await fetch(url,{method:'POST',headers:{Authorization:'Bearer '+key,'Content-Type':'application/json',Accept:'application/json'},body:JSON.stringify({text:text,only_indexes:onlyIndexes,overwrite:document.getElementById('auth-import-overwrite').checked})});
  const body=await readResponseBody(res);
  if(!res.ok){if(res.status===401)rejectManagementKey(key);const parsed=parseJSONBody(body);throw new Error(firstText(parsed.message,parsed.error,'HTTP '+res.status))}
  return parseJSONBody(body);
}
async function previewAuthImport(){
  resetImportRetry();
  setAuthImportBusy(true);setAuthImportStatus('正在识别账号格式...','');
  try{const result=await requestAuthImport(managementAuthImportPreviewApi);if(!result)return;renderAuthImportResults(result);setAuthImportStatus('识别完成：'+fmt(result.detected||0)+' 个账号，跳过 '+fmt(result.skipped||0)+' 项。',(result.detected||0)?'ok':'warn')}
  catch(e){setAuthImportStatus('识别失败：'+e.message,'bad')}
  finally{setAuthImportBusy(false)}
}
async function commitAuthImport(retry=false){
  if(retry&&(!retryImportIndexes.length||authImportTextEl.value!==retryImportText)){resetImportRetry();return}
  if(!confirm(tr('确认将识别出的账号写入 CPA 认证文件？')))return;
  setAuthImportBusy(true);setAuthImportStatus('正在转换并导入 CPA...','');
  try{
    const result=await requestAuthImport(managementAuthImportCommitApi,retry?retryImportIndexes:undefined);if(!result)return;
    retryImportIndexes=(result.items||[]).filter(item=>item.outcome==='failed').map(item=>item.index);
    retryImportText=retryImportIndexes.length?authImportTextEl.value:'';
    document.getElementById('auth-import-retry').hidden=!retryImportIndexes.length;
    document.getElementById('auth-import-overwrite').checked=false;
    renderAuthImportResults(result);
    const tone=(result.failed||0)?'warn':'ok';
    setAuthImportStatus('导入完成：成功 '+fmt(result.imported||0)+'，跳过 '+fmt(result.skipped||0)+'，失败 '+fmt(result.failed||0)+'。',tone);
    await load(true,true);
  }catch(e){setAuthImportStatus('导入失败：'+e.message,'bad')}
  finally{setAuthImportBusy(false)}
}
function renderAuthImportResults(result){
  const items=result.items||[];
  const renderItem=item=>{
    const warnings=(item.warnings||[]).map(v=>'<span class="auth-import-warning">'+esc(v)+'</span>').join('');
    const state=item.outcome?'':item.existing?'<span class="pill warn">已存在</span>':'<span class="pill ok">可导入</span>';
    const refresh=item.has_refresh_token?'<span class="pill ok">可刷新</span>':'<span class="pill danger">无 RT</span>';
    return '<div class="auth-import-result"><div><b>'+esc(item.email||item.file_name||'unknown')+'</b><span>'+esc(item.file_name||'-')+'</span></div><div class="auth-import-result-meta"><span class="pill">'+esc(item.source_format||'generic')+'</span><span class="pill">'+esc(item.plan_type||'unknown')+'</span>'+refresh+state+'</div><div class="auth-import-warnings">'+warnings+'</div></div>';
  };
  const groups=[['imported','成功'],['skipped','跳过'],['failed','失败']];
  const rows=items.some(item=>item.outcome)?groups.map(([status,label])=>{
    const group=items.filter(item=>item.outcome===status);
    return group.length?'<h3>'+esc(tr(label))+' ('+group.length+')</h3>'+group.map(renderItem).join(''):'';
  }).join(''):items.map(renderItem).join('');
  const errors=(result.errors||[]).map(v=>'<div class="auth-import-error">'+esc(v)+'</div>').join('');
  authImportResultsEl.innerHTML=rows+errors||'<div class="invalid-auth-empty">没有识别到可导入账号。</div>';
}
function parseAuthFileDeleteResult(res,body,requested){
  const status=res?res.status:0;
  const parsed=parseJSONBody(body);
  if(res&&res.ok){
    const deleted=Array.isArray(parsed.files)?parsed.files.map(fileNameOnly).filter(Boolean):requested.slice();
    return {ok:true,deleted:[...new Set(deleted)],message:''};
  }
  if(status===404&&authFileDeleteAlreadyApplied(res,body))return {ok:true,deleted:[],message:''};
  if(status===207){
    const deleted=Array.isArray(parsed.files)?parsed.files.map(fileNameOnly).filter(Boolean):[];
    const failed=Array.isArray(parsed.failed)?parsed.failed.map(item=>firstText(item&&item.name,item&&item.error)).filter(Boolean):[];
    if(failed.length)return {ok:false,deleted:[...new Set(deleted)],message:'HTTP 207 部分删除失败：'+failed.join('；')};
    return {ok:true,deleted:[...new Set(deleted)],message:''};
  }
  return {ok:false,deleted:[],message:'HTTP '+status+' '+body};
}
function codexAuthFiles(files){
  return (files||[]).filter(f=>{
    if(f.runtime_only)return false;
    const provider=String(f.provider||f.type||'').trim().toLowerCase();
    return provider==='codex' || provider.includes('codex');
  });
}
function xaiAuthFiles(files){
  return (files||[]).filter(f=>{
    if(f.runtime_only)return false;
    const provider=String(f.provider||f.type||'').trim().toLowerCase();
    const name=fileNameOnly(firstText(f.name,f.path,f.auth_index));
    return provider==='xai'||provider.includes('xai')||provider.includes('grok')||/^xai[-_.]/i.test(name);
  });
}
async function fetchAuthFilesForBatch(key,provider='codex'){
  if(!key)throw new Error('请填写 CPA 管理密钥。');
  const res=await fetch(managementAuthFilesApi,{headers:{Authorization:'Bearer '+key,Accept:'application/json'}});
  if(!res.ok){
    const body=await res.text();
    if(res.status===401)rejectManagementKey(key);
    throw new Error('HTTP '+res.status+' '+body);
  }
  const data=await res.json();
  const files=data.files||[];
  return provider==='xai'?xaiAuthFiles(files):provider==='all'?files.filter(f=>!f.runtime_only):codexAuthFiles(files);
}
async function previewBatchProxyTargets(){
  const key=batchProxyKey();
  if(!key){missingBatchProxyKey();return}
  setBatchProxyStatus('正在读取 Codex 认证文件...','');
  try{
    const files=await fetchAuthFilesForBatch(key);
    setBatchProxyStatus(files.length?('将写入 '+files.length+' 个 Codex 认证文件。'):'没有找到可写入的 Codex 认证文件。',files.length?'ok':'warn');
  }catch(e){
    setBatchProxyStatus('预览失败：'+e.message,'bad');
  }
}
async function applyBatchProxy(){
  const proxy=(batchProxyUrlEl.value||'').trim();
  const key=batchProxyKey();
  if(!key){missingBatchProxyKey();return}
  if(!proxy){setBatchProxyStatus('请先填写代理地址。','warn');return}
  await writeBatchProxy(proxy,'批量写入完成：成功 ','批量写入失败：','正在写入：成功 ');
}
async function clearBatchProxy(){
  const key=batchProxyKey();
  if(!key){missingBatchProxyKey();return}
  await writeBatchProxy('','清除完成：成功 ','清除失败：','正在清除：成功 ');
}
async function writeBatchProxy(proxy,donePrefix,failPrefix,progressPrefix){
  const key=batchProxyKey();
  const applyBtn=document.getElementById('batch-proxy-apply');
  const previewBtn=document.getElementById('batch-proxy-preview');
  const clearBtn=document.getElementById('batch-proxy-clear');
  applyBtn.disabled=true; previewBtn.disabled=true; clearBtn.disabled=true;
  try{
    setBatchProxyStatus('正在读取 Codex 认证文件...','');
    const files=await fetchAuthFilesForBatch(key);
    if(!files.length){setBatchProxyStatus('没有找到可写入的 Codex 认证文件。','warn');return}
    let ok=0,failed=0;
    for(const file of files){
      const name=String(file.name||file.id||'').trim();
      if(!name){failed++;continue}
      const res=await fetch(managementAuthFieldsApi,{
        method:'PATCH',
        headers:{Authorization:'Bearer '+key,'Content-Type':'application/json',Accept:'application/json'},
        body:JSON.stringify({name:name,proxy_url:proxy})
      });
      if(res.ok){ok++}else{failed++}
      setBatchProxyStatus(progressPrefix+ok+' / 失败 '+failed+' / 总计 '+files.length,'');
    }
    setBatchProxyStatus(donePrefix+ok+' 个，失败 '+failed+' 个。',failed?'warn':'ok');
  }catch(e){
    setBatchProxyStatus(failPrefix+e.message,'bad');
  }finally{
    applyBtn.disabled=false; previewBtn.disabled=false; clearBtn.disabled=false;
  }
}
function syncLanguageControl(){if(languageEl)languageEl.value=languageMode()}
function switchPage(page){
  activePage=page;
  const pool=homePool(),name=endpointName()||historicalDetail;
  const title=page==='overview'?tr('首页'):page==='providers'?tr('历史用量'):pool?poolTitle(pool.name):name||poolTitle(page);
  document.getElementById('page-title').textContent=title;
  document.getElementById('export-logs').hidden=page==='overview'||!!pool;
  if(page==='overview')renderHome();
  document.querySelectorAll('.tab[data-target]').forEach(btn=>{
    const on=btn.dataset.target===page;btn.classList.toggle('active',on);btn.setAttribute('aria-selected',String(on));
  });
  const pages=document.getElementById('provider-pages');
  if(name && page.startsWith('provider-')){
    if(pages.firstElementChild?.dataset.page!==page)pages.innerHTML=providerPageHTML(name);
    if(lastData){renderSingleProviderPage(lastData,name);loadActiveProviderReport()}
  }else if(pages.firstElementChild)pages.replaceChildren();
  const content=page==='xai'||page==='claude'?'codex':page.startsWith('files-')?'pool-files':page;
  document.querySelectorAll('[data-page]').forEach(el=>el.classList.toggle('page-on',el.dataset.page===content));
  if(content==='pool-files')renderFileTable();
  else if(lastData){
    if(page==='providers'){
      renderProviderPage(lastData);
      replaceMarkup('history-pools',['codex','xai','claude'].filter(k=>poolAccounts(lastData,k).length).map(k=>routeLink(k,poolTitle(k),'ghost')).join(''));
    }else if(content==='codex')renderPoolPage(lastData);
  }
  applyLocale();
}
function providerID(name){return 'provider-'+btoa(unescape(encodeURIComponent(name||'unknown'))).replace(/=+$/,'').replace(/\+/g,'-').replace(/\//g,'_')}
function providerLabel(name){
  name=String(name||'unknown').trim()||'unknown';
  if(name.startsWith('openai-compatible-'))return name.slice('openai-compatible-'.length)||name;
  if(name.startsWith('openai-compatibility-'))return name.slice('openai-compatibility-'.length)||name;
  if(name.startsWith('openai-compatibility:')){
    const parts=name.split(':');
    if(parts[1])return parts[1];
  }
  return name;
}
function providerPageHTML(name){
  const id=providerID(name);
  return '<section data-page="'+id+'">'+
    '<div class="headline-metrics">'+
        '<div class="metric" style="--accent:var(--blue)"><div class="label">请求数</div><div class="value" id="'+id+'-requests">-</div><div class="sub" id="'+id+'-success">成功率 -</div></div>'+
        '<div class="metric" style="--accent:var(--blue)"><div class="label">已计价金额</div><div class="value" id="'+id+'-cost">-</div><div class="sub" id="'+id+'-cost-sub">按模型价格估算</div></div>'+
        '<div class="metric" style="--accent:var(--orange)"><div class="label">缓存 Token</div><div class="value" id="'+id+'-cache">-</div><div class="sub" id="'+id+'-cache-share">缓存率 -</div></div>'+
        '<div class="metric"><div class="label">成功率</div><div class="value" id="'+id+'-success-value">—</div></div>'+
    '</div>'+
    '<details class="section pending-details" id="'+id+'-pending" hidden><summary></summary><div class="section-body"></div></details>'+
    '<section class="section" style="margin-top:8px" id="'+id+'-quota" hidden><h2><span>Codex 上游额度</span><span class="mini">来自上游响应，不是本地 Token 统计</span></h2><div class="section-body"><div class="cards" id="'+id+'-quota-windows"></div></div></section>'+
    '<section class="section extra-metrics"><h2>更多指标</h2><div class="cards section-body">'+
        '<div class="metric" style="--accent:var(--cyan)"><div class="label">总 Token</div><div class="value" id="'+id+'-total">-</div><div class="sub">当前 Provider</div></div>'+
        '<div class="metric" style="--accent:var(--cyan)"><div class="label">输入 Token</div><div class="value" id="'+id+'-input">-</div><div class="sub" id="'+id+'-input-share">占比 -</div></div>'+
        '<div class="metric" style="--accent:var(--violet)"><div class="label">输出 Token</div><div class="value" id="'+id+'-output">-</div><div class="sub" id="'+id+'-output-share">占比 -</div></div>'+
        '<div class="metric" style="--accent:var(--red)"><div class="label">429 次数</div><div class="value bad" id="'+id+'-429">-</div><div class="sub">限流次数</div></div>'+
        '<div class="metric" style="--accent:var(--cyan)"><div class="label">模型数</div><div class="value" id="'+id+'-models-count">-</div><div class="sub">此 Provider</div></div>'+
        '<div class="metric" style="--accent:var(--blue)"><div class="label">平均耗时</div><div class="value" id="'+id+'-latency">-</div><div class="sub" id="'+id+'-latency-sub">慢请求 -</div></div>'+
        '<div class="metric" style="--accent:var(--cyan)"><div class="label">首 Token</div><div class="value" id="'+id+'-ttft">-</div><div class="sub" id="'+id+'-ttft-sub">慢首包 -</div></div>'+
        '<div class="metric" style="--accent:var(--violet)"><div class="label">输出速度</div><div class="value" id="'+id+'-throughput">-</div><div class="sub">输出 Token / 秒</div></div>'+
    '</div></section>'+
    '<section class="section"><h2>Token 结构</h2><div class="section-body"><div class="mix" id="'+id+'-mix"></div></div></section>'+
    '<section class="section" style="margin-top:8px"><h2><span>供应商运营</span><button type="button" disabled id="'+id+'-edit-budget">编辑共享预算</button></h2><div class="section-body"><p class="muted" id="'+id+'-report-status" role="status"></p><div class="cards" id="'+id+'-report-cards"></div><h3>费用与用量趋势</h3><p class="muted" id="'+id+'-trend-range"></p><div class="scroll model-table-wrap" style="max-height:320px"><table><thead><tr><th>时间</th><th>请求</th><th>总 Token</th><th>估算费用</th><th>未定价 Token</th></tr></thead><tbody id="'+id+'-report-trend"></tbody></table></div></div></section>'+
    '<section class="section" style="margin-top:8px"><h2><span>模型排行</span><span class="mini">'+esc(name)+'</span></h2><div class="scroll model-table-wrap"><table><thead><tr><th>模型</th><th>Provider</th><th>请求</th><th>总 Token</th><th class="num">费用</th><th>基础单价 · 美元 / 百万 Token</th><th>性能</th><th>输入</th><th>输出</th><th>缓存</th><th>缓存率</th></tr></thead><tbody id="'+id+'-models"></tbody></table></div></section>'+
    '<section class="section" style="margin-top:8px"><h2><span>最近请求</span><select aria-label="失败分类" id="'+id+'-failure-kind"><option value="">全部分类</option><option value="cancelled">客户端取消</option><option value="5xx">明确的上游 5xx</option><option value="unknown">失败状态未知</option><option value="legacy_599">旧 599 · 来源未区分</option><option value="after_first_token">首 Token 后失败</option></select><button type="button" id="'+id+'-recent-filter">全部请求 · 只看失败</button></h2><div class="scroll recent-table-wrap"><table><thead><tr><th>模型</th><th>耗时</th><th>Tokens</th><th>费用</th><th>详情</th></tr></thead><tbody id="'+id+'-recent"></tbody></table></div></section>'+
    '<div class="pager" id="'+id+'-report-pages"></div></section>';
}
const i18nEn={
 '已计价金额':'Priced amount','预览回填':'Preview backfill','可回填请求':'Requests eligible for backfill','计价单价':'Unit rates',
 '按上游计量单位':'Upstream measurement','计量名称':'Measurement name','上游单位':'Upstream unit','美元 / 单位':'USD per unit',
 'CPA 模型渠道':'CPA model channel','读取渠道模型':'Load channel models','渠道目录不可用，可手动输入模型':'Catalog unavailable. Enter a model ID manually.',
 '客户端取消':'Client cancellation','失败状态未知':'Failure without status','旧 599 · 来源未区分':'Legacy 599 · origin unknown','首 Token 后失败':'Failure after first token',
 '失败分类':'Failure category','全部分类':'All categories','明确的上游 5xx':'Reported upstream 5xx','无适用报价':'No applicable quote','缺少适用的分项费率':'Missing applicable rate',
 '失败且缺计量，费用待确认':'Failed with missing usage; cost unknown','旧版估算缺价':'Unpriced legacy estimate','执行明细':'Execution details',
 '客户端别名':'Client alias','路由模型':'Routed model','响应模型':'Response model','请求档位':'Requested tier','出站档位':'Outbound tier','响应档位':'Response tier',
 '百万 Token':'million tokens','秒':'second','张':'image','字符':'character','笔请求':'requests','计量单位':'unit','所查价格目录':'Price catalog checked',

  '工作区':'Workspace','管理工具':'Management tools','更多指标':'More metrics','导航':'Navigation','供应商':'Providers',
  '在本机记住':'Remember on this device','忘记此设备':'Forget this device','密钥保存在此浏览器，同源页面脚本可读取':'Stored in this browser and accessible to same-origin scripts',
  '在本机记住':'Remember on this device','忘记此设备':'Forget this device',
  '密钥保存在此浏览器，同源页面脚本可读取':'The key is stored in this browser and can be read by scripts on the same origin.',
  '仅重试失败项':'Retry failed items only','最近有效额度观测':'Last valid quota observation',
  '仅失败 · 显示全部':'Failures only · Show all','全部请求 · 只看失败':'All requests · Show failures',
  '仅显示最近 240 个时间桶，全期总计见上方':'Showing the latest 240 intervals. Totals cover the full period.',
  '用量写入失败':'Usage write failures','账号状态更新失败':'Account state update failures',
  '供应商运营':'Provider operations',
  '编辑共享预算':'Edit shared budget',
  '费用与用量趋势':'Cost and usage over time',
  '估算费用':'Estimated cost',
  '未定价 Token':'Unpriced tokens',
  '当前统计窗口暂无请求':'No requests in the selected period',
  '额度未被观测到':'No quota observation',
  '共享月预算（USD，留空删除；仅提示）':'Shared monthly budget (USD; leave blank to remove; advisory only)',
  '正在加载供应商报表...':'Loading provider report...',
  '供应商报表加载失败':'Failed to load provider report',
  '共享预算保存失败':'Failed to save shared budget',
  '共享预算已保存，稍后生效':'Shared budget saved; waiting for configuration reload',
  '其他管理员已更新此预算，请刷新后重试':'Another administrator changed this budget; refresh and retry',
  '预算金额无效':'Invalid budget amount',
  '共享月预算':'Shared monthly budget',
  '未设置预算':'No budget configured',
  '预算配置无效':'Invalid budget configuration',
  '估算不完整':'Incomplete estimate',
  '接近预算':'Approaching budget',
  '达到或超过预算':'At or above budget',
  '预算内':'Within budget',
  '仅估算，不是实际上游账单':'Estimate only, not the actual supplier bill',
  '其他状态':'Other statuses',
  '模型排行':'Top models',
  '最近请求':'Recent requests',
  'Codex 上游额度':'Upstream Codex quota',
  '来自上游响应，不是本地 Token 统计':'Reported by the upstream, separate from local token counts',
  '上游未提供':'Not reported by the upstream',
  '额度快照已过期':'Quota observation expired',
  '观测时间':'Observed at',
  '主额度窗口':'Primary quota window',
  '次额度窗口':'Secondary quota window',
  '一次性启动额度窗口':'Activate quota windows once',
  '一次性启动 Codex 额度窗口':'Activate Codex quota windows once',
  '关闭一次性额度启动':'Close one-shot quota activation',
  '先预览，不会发送模型请求。默认仅选择至少一个明确上报窗口且所有上报窗口均完全新鲜的账号；执行时会发送一个最小真实 Codex 请求，不保证恰好消耗一个 Token。':'Previewing sends no model request. By default, an account is selected only when at least one window is explicitly reported and every reported window is completely fresh. Running sends one minimal real Codex request per account; an exact one-token cost is not guaranteed.',
  '强制恢复模式（必须明确选择账号，可绕过新鲜窗口检查）':'Force recovery mode (explicit account selection required; bypasses fresh-window checks)',
  '等待预览新鲜账号。':'Waiting to preview fresh accounts.',
  '选择':'Select',
  'Primary 上报窗口（前 → 后）':'Primary reported window (before → after)',
  'Secondary 上报窗口（前 → 后）':'Secondary reported window (before → after)',
  '判定 / 结果':'Decision / result',
  '上一页':'Previous',
  '下一页':'Next',
  '我确认执行会消耗少量真实 Codex 额度，并且成功请求无法撤销。':'I understand this consumes a small amount of real Codex quota and a successful request cannot be undone.',
  '预览新鲜账号':'Preview fresh accounts',
  '仅执行选中账号一次':'Activate selected accounts once',
  '强制恢复模式：请明确勾选账号后重新预览。':'Force recovery mode: explicitly select accounts, then preview again.',
  '强制恢复模式必须先明确勾选账号。':'Force recovery mode requires explicitly selected accounts.',
  '正在读取账号；完成后请明确选择强制恢复账号。':'Loading accounts; explicitly select force-recovery accounts when complete.',
  '账号清单已载入；请明确勾选账号后再次预览强制模式。':'Account list loaded. Explicitly select accounts, then preview force mode again.',
  '正在预览选中的强制恢复账号...':'Previewing selected force-recovery accounts...',
  '正在读取额度并预览新鲜账号...':'Reading quota and previewing fresh accounts...',
  '额度启动预览失败：':'Quota activation preview failed: ',
  '预览中：':'Previewing: ',
  '执行中：':'Running: ',
  '预览完成，请核对并确认选中账号。':'Preview complete. Review and confirm the selected accounts.',
  '一次性执行完成，请核对每个账号的验证结果。':'One-shot run complete. Review each account verification result.',
  '预览失败：':'Preview failed: ',
  '执行失败：':'Run failed: ',
  '额度启动执行失败：':'Quota activation run failed: ',
  '执行':'Run',
  '预览':'Preview',
  '可执行':'eligible',
  '异常':'issues',
  '选择账号':'Select account',
  '未知':'Unknown',
  '存在性未知':'Presence unknown',
  '明确未上报':'Explicitly absent',
  '周期 ':'Duration ',
  '倒计时 ':'Countdown ',
  '强制模式会对选中账号发送真实 Codex 请求。确认仅执行一次？':'Force mode sends a real Codex request for each selected account. Confirm one-shot execution?',
  '将对选中的新鲜账号发送最小真实 Codex 请求。确认仅执行一次？':'Send one minimal real Codex request for each selected fresh account?',
  '正在启动一次性额度请求...':'Starting one-shot quota requests...',
  '符合条件':'Eligible',
  '未选择':'Not selected',
  'Provider 不匹配':'Wrong provider',
  '账号已禁用':'Account disabled',
  '账号已过期':'Account expired',
  '账号不可用':'Account unavailable',
  '账号身份不稳定':'Unstable account identity',
  '缺少可用凭据':'Missing usable credential',
  '额度读取失败':'Quota read failed',
  '额度存在性未知或数据矛盾':'Unknown window presence or contradictory quota',
  'Primary 上报窗口不新鲜':'Reported primary window is not fresh',
  'Secondary 上报窗口不新鲜':'Reported secondary window is not fresh',
  '尚未确认活跃窗口已刷新，且安全边界尚未到达':'No active-to-fresh reset or elapsed safe boundary has been established',
  '额度周期状态读取失败':'Failed to read quota-cycle state',
  '预览后账号清单已变化':'Account inventory changed after preview',
  '账号已不再符合条件':'Account is no longer eligible',
  '预览时不符合条件':'Not eligible in preview',
  '排队中':'Queued',
  '重新校验中':'Revalidating',
  '已保留周期':'Reserved',
  '已发送':'Dispatched',
  '所有上报窗口均已验证':'All reported windows verified',
  '仅部分上报窗口已验证':'Only some reported windows verified',
  '未获得成功模型响应':'No successful model response',
  '已发送但验证未知':'Sent; verification unknown',
  'eligible':'Eligible',
  'not_selected':'Not selected',
  'wrong_provider':'Wrong provider',
  'disabled':'Disabled',
  'expired':'Expired',
  'unavailable':'Unavailable',
  'unstable_identity':'Unstable account identity',
  'missing_credential':'Missing usable credential',
  'quota_read_failed':'Quota read failed',
  'unknown_quota':'Unknown window presence or contradictory quota',
  'primary_not_fresh':'Reported primary window is not fresh',
  'secondary_not_fresh':'Reported secondary window is not fresh',
  'duplicate_cycle':'No active-to-fresh reset or elapsed safe boundary has been established',
  'cycle_state_failed':'Failed to read quota-cycle state',
  'inventory_changed':'Account inventory changed after preview',
  'no_longer_eligible':'Account is no longer eligible',
  'preview_not_eligible':'Not eligible in preview',
  'queued':'Queued',
  'revalidating':'Revalidating',
  'reserved':'Reserved',
  'dispatched':'Dispatched',
  'verified':'All reported windows verified',
  'partial':'Only some reported windows verified',
  'failed_before_send':'Failed without a successful model response',
  'sent_unknown':'Sent; verification unknown',
  '账号 JSON 导入':'Import account JSON',
  '窗口：':'Window: ',
  '数据库：':'DB: ',
  '更新时间：':'Updated: ',
  '按账号聚合 CPA usage：Token 消耗、缓存率、请求健康、账号当前上报的动态额度窗口和最近异常。':'Aggregate CPA usage by account: tokens, cache rate, request health, dynamically reported quota windows, and recent anomalies.',
  '语言':'Language',
  '中文':'Chinese',
  '批量写入代理':'Batch proxy',
  '批量写入 Codex 代理':'Batch write Codex proxy',
  '关闭批量写入代理':'Close batch proxy writer',
  '代理地址':'Proxy URL',
  '管理密钥':'Management key',
  'CPA 管理密钥':'CPA management key',
  '只写入 Codex 认证文件的 ':'Only writes the ',
  ' 字段。填写 ':' field of Codex auth files. Enter ',
  ' 可批量直连，留空不会执行。':' for direct connections; blank input will not run.',
  '等待输入代理地址。':'Waiting for a proxy URL.',
  '清除所有代理':'Clear all proxies',
  '预览数量':'Preview count',
  '应用':'Apply',
  '请填写 CPA 管理密钥。':'Enter the CPA management key.',
  '请在页面顶部填写 CPA 管理密钥后重试。':'Enter the CPA management key at the top of the page, then retry.',
  '正在读取 Codex 认证文件...':'Reading Codex auth files...',
  '将写入 ':'Will write ',
  ' 个 Codex 认证文件。':' Codex auth files.',
  '没有找到可写入的 Codex 认证文件。':'No writable Codex auth files found.',
  '预览失败：':'Preview failed: ',
  '请先填写代理地址。':'Enter the proxy URL first.',
  '正在写入：成功 ':'Writing: success ',
  '正在清除：成功 ':'Clearing: success ',
  ' / 失败 ':' / failed ',
  ' / 总计 ':' / total ',
  '批量写入完成：成功 ':'Batch write complete: success ',
  '清除完成：成功 ':'Clear complete: success ',
  ' 个，失败 ':' files, failed ',
  ' 个。':' files.',
  '批量写入失败：':'Batch write failed: ',
  '清除失败：':'Clear failed: ',
  '管理密钥备用输入':'Fallback management key',
  'CPA 管理密码备用输入':'Fallback CPA management key',
  '统计窗口':'Time window',
  '最近 24 小时':'Last 24 hours',
  '今天':'Today',
  '最近 7 天':'Last 7 days',
  '最近 30 天':'Last 30 days',
  '全部':'All',
  '刷新':'Refresh',
  '导出日志':'Export logs',
  '关闭导出日志':'Close log export',
  '账号':'Account',
  '全部账号':'All accounts',
  '接入点':'Endpoint',
  '全部接入点':'All endpoints',
  '日期':'Date',
  '全部模型':'All models',
  '状态':'Status',
  '全部状态':'All statuses',
  '格式':'Format',
  '按当前页面范围导出请求日志。':'Export request logs for the current page scope.',
  '正在导出日志...':'Exporting logs...',
  '导出完成。':'Export complete.',
  'CPA 多 Key 用量':'CPA multi-key usage',
  '按 CPA 对外 Key 聚合模型、协议和 Token 额度':'Aggregated by CPA external key, model, protocol, and token usage',
  '协议':'Protocol',
  'Token / 费用':'Tokens / cost',
  '暂无 Key 数据':'No key data',
  '统计页面':'Usage pages',
  'Codex 账号池':'Codex accounts',
  'xAI 账号池':'xAI accounts',
  'AI 总览':'AI overview',
  '显示接入点':'Show endpoints',
  '导出 CSV':'Export CSV',
  '导出 JSON':'Export JSON',
  '运行总览':'Runtime overview',
  '请求 / Token / 缓存 / 限流':'Requests / tokens / cache / limits',
  '请求数':'Requests',
  '成功率 -':'Success -',
  '总 Token':'Total tokens',
  'Codex 账号池合计':'Codex account pool total',
  'xAI 账号池合计':'xAI account pool total',
  '费用估算':'Estimated cost',
  '按模型价格估算':'Based on model prices',
  '输入 Token':'Input tokens',
  '占比 -':'Share -',
  '输出 Token':'Output tokens',
  '缓存 Token':'Cache tokens',
  '缓存率 -':'Cache rate -',
  '429 次数':'429s',
  '限流/额度打满':'Rate limit / quota full',
  '免费额度耗尽 / 短期限流':'Free usage exhausted / temporary rate limit',
  '自动禁用':'Auto ban',
  '不可用状态':'Unavailable states',
  '活跃账号':'Active accounts',
  '可识别账号':'Recognized accounts',
  '窗口 2 额度估算':'Window 2 quota estimate',
  '按账号额度快照估算':'Estimated from account quota snapshots',
  '按账号最近探测到的窗口 2 估算':'Estimated from each account\'s latest window 2 probe',
  '额度触发':'Quota trigger',
  '默认关闭':'Off by default',
  'Top 账号占比':'Top account share',
  'Token 集中度':'Token concentration',
  '429 最多':'Most 429s',
  '平均耗时':'Avg latency',
  '慢请求 -':'Slow requests -',
  '首 Token':'First token',
  '慢首包 -':'Slow first token -',
  '输出速度':'Output speed',
  '输出 Token / 秒':'Output tokens / sec',
  '风险洞察':'Risk insights',
  '健康 / 异常 / 集中度':'Health / anomalies / concentration',
  '用量趋势':'Usage trend',
  '请求数 / 总 Token / 输出 Token':'Requests / total tokens / output tokens',
  '请求':'Requests',
  'Token 结构':'Token mix',
  '缓存命中率 = Read / 总输入':'Cache hit rate = read / total input',
  '模型排行':'Model ranking',
  '仅 Codex 账号池':'Codex account pool only',
  '仅 xAI 账号池':'xAI account pool only',
  '模型':'Model',
  '别名':'Alias',
  '费用':'Cost',
  '输入':'Input',
  '输出':'Output',
  '缓存':'Cache',
  '缓存率':'Cache rate',
  '账号池运营台':'Account operations',
  '搜索、排序、分页承载大量账号':'Search, sort, and page large account pools',
  '搜索账号、邮箱或 AuthIndex':'Search account, email, or AuthIndex',
  '账号排序方式':'Account sort',
  '按 Token':'By tokens',
  '按费用':'By cost',
  '按动态窗口余量':'By dynamic window remaining',
  '按动态窗口总额度':'By dynamic window total quota',
  '按平均耗时':'By avg latency',
  '按 401 失效':'By 401 invalid',
  '按 402 工作区':'By 402 workspace',
  '按外部消耗':'By external use',
  '按触发状态':'By trigger status',
  '按额度已用':'By quota used',
  '按缓存率':'By cache rate',
  '按 429':'By 429s',
  '按成功率':'By success rate',
  '按最近使用':'By recent use',
  '账号每页数量':'Accounts per page',
  '上一页账号':'Previous account page',
  '上一页':'Previous',
  '下一页账号':'Next account page',
  '下一页':'Next',
  '当前结果':'Current results',
  '费用合计':'Total cost',
  '风险账号':'Risk accounts',
  '401 失效':'401 invalid',
  '403 拒绝':'403 forbidden',
  '402 工作区':'402 workspace',
  '429 禁用':'429 banned',
  '429 状态':'429 states',
  '点击管理':'Manage',
  '点击处理':'Resolve',
  '点击解除':'Release',
  '无 401':'No 401',
  '无 402':'No 402',
  '无 403':'No 403',
  '无 429':'No 429',
  '已停用':'Unavailable',
  '自动恢复':'Auto recovery',
  '已配置':'Configured',
  '管理 401 失效账号':'Manage 401 invalid accounts',
  '管理 402 工作区失效账号':'Manage 402 deactivated workspace accounts',
  '管理 429 禁用账号':'Manage 429 banned accounts',
  '关闭 401 管理':'Close 401 manager',
  '关闭 402 管理':'Close 402 manager',
  '关闭 429 管理':'Close 429 manager',
  '删除所有 401 账号':'Delete all 401 accounts',
  '处理所有 401 账号':'Resolve all 401 accounts',
	'确认处理所有 401 账号？文件型会删除 JSON，运行时凭据只在本次运行禁用。':'Resolve all 401 accounts? Physical JSON files will be deleted; runtime credentials will only be disabled for this run.',
	'确认处理选中的 401 账号？文件型会删除 JSON，运行时凭据只在本次运行禁用。':'Resolve the selected 401 accounts? Physical JSON files will be deleted; runtime credentials will only be disabled for this run.',
	'确认将选中的运行时凭据在本次运行中禁用？重启或凭据来源重新连接后可能再次出现。':'Disable the selected runtime credentials for this run? They may return after restart or source reconnection.',
	'正在处理所有 401 账号...':'Resolving all 401 accounts...',
	'正在处理选中的 401 账号...':'Resolving selected 401 accounts...',
	'正在禁用运行时凭据...':'Disabling runtime credentials...',
  '删除所有 402 账号':'Delete all 402 accounts',
  '解除所有 429':'Release all 429',
  '已选 0 / 共 0 个':'Selected 0 / 0',
  '等待选择 401 账号。':'Waiting for 401 account selection.',
  '等待选择 402 账号。':'Waiting for 402 account selection.',
  '等待选择 429 账号。':'Waiting for 429 account selection.',
  '全选当前页':'Select current page',
  '删除选中':'Delete selected',
  '处理选中':'Resolve selected',
  '解除选中':'Release selected',
  '解除':'Release',
  '管理 401 失效账号':'Manage 401 invalid accounts',
  '疑似外部消耗':'Suspected external use',
  '触发异常':'Trigger issues',
  '额度最高':'Highest quota use',
  '缓存最低':'Lowest cache',
  '账号':'Account',
  '接入点':'Endpoint',
  '成功率':'Success rate',
  '性能':'Performance',
  '总 Token / 费用':'Total tokens / cost',
  '窗口 1':'Window 1',
  '错误状态':'Error state',
  '恢复时间':'Recovery time',
  '错误':'Errors',
  '窗口 2 / 额度预估':'Window 2 / quota estimate',
  '最近':'Recent',
  '状态':'Status',
  '自动禁用状态':'Auto-ban status',
  'xAI 账号状态':'xAI account states',
  '401/403 更换认证后解除，免费额度耗尽按 24 小时恢复，普通 429 短期退避':'401/403 clear after credential replacement; free usage exhaustion recovers after 24 hours; ordinary 429 uses a short cooldown',
  '429 按 reset_at 恢复，401 重新登录后解除':'429 recovers at reset_at; 401 clears after re-login',
  '429 按 reset_at 恢复，401/402 处理认证文件后解除':'429 recovers at reset_at; 401/402 clear after credential handling',
  '显示 0 / 0 个自动禁用账号':'Showing 0 / 0 auto-banned accounts',
  '自动禁用每页数量':'Auto-bans per page',
  '上一页自动禁用账号':'Previous auto-ban page',
  '下一页自动禁用账号':'Next auto-ban page',
  '窗口':'Window',
  '原因':'Reason',
  '封禁时间':'Banned at',
  '检测时间':'Detected at',
  '解禁时间':'Release at',
  '类型':'Type',
  '剩余':'Remaining',
  '最近请求':'Recent requests',
  'Codex 最近 30 条':'Latest 30 Codex requests',
  'xAI 最近 30 条':'Latest 30 xAI requests',
  '耗时':'Latency',
  '详情':'Details',
  'AI 接入点总览':'AI endpoint overview',
  '不计入 Codex 账号池价格和额度':'Excluded from Codex account costs and quotas',
  '其他 AI Provider 合计':'Other AI provider total',
  'Provider 限流':'Provider rate limits',
  '模型数':'Models',
  '按模型聚合':'Grouped by model',
  'Top 接入点':'Top endpoint',
  '其他 AI Provider':'Other AI providers',
  'Provider / 接入点总览':'Provider / endpoint overview',
  '按 Provider 名称聚合，不进入 Codex 账号池':'Grouped by provider name, excluded from Codex accounts',
  '账号数':'Accounts',
  '其他 AI Provider 最近 30 条':'Latest 30 other AI provider requests',
  '独立 Provider 统计，不进入 Codex 账号池':'Per-provider stats, excluded from Codex accounts',
  '当前 Provider':'Current provider',
  '限流次数':'Rate limits',
  '此 Provider':'This provider',
  '暂无其他 AI Provider':'No other AI providers',
  '暂无趋势数据':'No trend data',
  '没有匹配的账号。':'No matching accounts.',
  '当前没有被自动禁用的 Codex 账号':'No Codex accounts are currently auto-banned.',
  '当前没有 xAI 异常账号':'No xAI accounts currently have an error state.',
  '当前没有 401 失效账号。':'No 401 invalid accounts.',
  '当前没有 402 工作区失效账号。':'No 402 deactivated workspace accounts.',
  '当前没有 429 禁用账号。':'No 429 banned accounts.',
  '正在刷新 401 账号...':'Refreshing 401 accounts...',
  '正在刷新 402 账号...':'Refreshing 402 accounts...',
  '正在刷新 429 账号...':'Refreshing 429 accounts...',
  '请在页面顶部填写 CPA 管理密钥后重试。':'Enter the CPA management key at the top and retry.',
  '没有可删除的认证文件。':'No credential files can be deleted.',
  '没有可处理的 401 账号。':'No actionable 401 accounts.',
  '正在刷新并核对 401 账号...':'Refreshing and verifying 401 accounts...',
  '正在同步解除插件 401 状态...':'Synchronizing plugin 401 state...',
  '处理完成，正在刷新统计...':'Processing complete; refreshing stats...',
  '已取消处理，未修改认证文件。':'Cancelled; no credential files were changed.',
  '已全选当前页 401 账号。':'Selected the current page of 401 accounts.',
  '已全选当前页 402 账号。':'Selected the current page of 402 accounts.',
  '已全选当前页 429 账号。':'Selected the current page of 429 accounts.',
  '确认删除选中的 401 认证文件？':'Delete the selected 401 credential files?',
  '确认删除所有 401 认证文件？':'Delete all 401 credential files?',
  '正在删除选中的 401 认证文件...':'Deleting selected 401 credential files...',
  '正在删除所有 401 认证文件...':'Deleting all 401 credential files...',
  '确认删除选中的 402 认证文件？':'Delete the selected 402 credential files?',
  '确认删除所有 402 认证文件？':'Delete all 402 credential files?',
  '正在删除选中的 402 认证文件...':'Deleting selected 402 credential files...',
  '正在删除所有 402 认证文件...':'Deleting all 402 credential files...',
  '删除完成，正在刷新统计...':'Delete complete, refreshing stats...',
  '删除成功，正在刷新统计...':'Deleted successfully, refreshing stats...',
  '删除成功，统计已刷新。':'Deleted successfully. Stats refreshed.',
  '删除失败：':'Delete failed: ',
  '没有可解除的 429 禁用账号。':'No releasable 429 banned accounts.',
  '确认解除选中的 429 禁用账号？':'Release the selected 429 banned accounts?',
  '确认解除所有 429 禁用账号？':'Release all 429 banned accounts?',
  '正在解除选中的 429 禁用账号...':'Releasing selected 429 banned accounts...',
  '正在解除所有 429 禁用账号...':'Releasing all 429 banned accounts...',
  '解除成功，正在刷新统计...':'Release succeeded, refreshing stats...',
  '解除失败：':'Release failed: ',
  '未找到这个 401 账号。':'This 401 account was not found.',
  '正在启动 Codex OAuth 登录...':'Starting Codex OAuth login...',
  'OAuth 启动响应缺少 url 或 state':'OAuth start response is missing url or state',
  '授权链接：':'Authorization link:',
  '已打开 Codex OAuth，等待登录完成...':'Codex OAuth opened, waiting for login...',
  'OAuth 启动失败：':'OAuth start failed: ',
  'OAuth 等待超时':'OAuth wait timed out',
  'OAuth 失败':'OAuth failed',
  'OAuth 登录失败：':'OAuth login failed: ',
  '打开登录页':'Open login page',
  '复制授权链接':'Copy auth link',
  '授权链接已复制。':'Authorization link copied.',
  '复制失败，请右键复制链接。':'Copy failed; right-click the link to copy it.',
  'OAuth 成功：同名认证文件已更新，401 状态会随刷新解除。':'OAuth succeeded: the same credential file was updated, and the 401 state will clear after refresh.',
  '已找到相同邮箱的新认证文件，是否删除旧的 401 文件？':'A new credential file with the same email was found. Delete the old 401 file?',
  'OAuth 成功：已找到同邮箱新文件，旧文件未删除。':'OAuth succeeded: same-email new file found; old file was not deleted.',
  'OAuth 成功，但没有找到相同邮箱的新文件；不会删除旧认证文件。':'OAuth succeeded, but no new file with the same email was found; the old credential file will not be deleted.',
  '非文件型记录':'Non-file record',
  '物理 JSON':'Physical JSON',
  '运行时凭据':'Runtime credential',
  '历史记录':'Legacy record',
  '无可操作认证源':'No actionable credential source',
  '仅本次运行':'Current run only',
  '本次运行禁用':'Disable for this run',
  '不可删除':'Not deletable',
  '删除或替换认证文件后解除':'Clears after deleting or replacing the credential file',
  '需处理':'Needs action',
  'Team 工作区失效，删除或替换 json 后解除':'Team workspace deactivated; delete or replace the JSON to clear',
  '当前没有工作区失效':'No workspace deactivation',
  '暂无模型数据':'No model data',
  '暂无 Provider 数据':'No provider data',
  '暂无请求记录':'No request records',
  '导出失败：':'Export failed: ',
  '已清除备用管理密钥；页面需要 CPA 管理密钥加载统计。':'Cleared fallback management key. The page needs the CPA management key to load usage data.',
  '请填写备用 CPA 管理密钥后刷新。':'Enter the fallback CPA management key and refresh.',
  '请填写备用 CPA 管理密钥后导出。':'Enter the fallback CPA management key before exporting.',
  '备用管理密钥不正确，已清除临时保存值。':'Fallback management key is incorrect. The temporary value was cleared.',
  '管理接口':'Management API',
  '加载中...':'Loading...',
  '正在更新当前窗口...':'Updating current window...',
  '缓存数据，后台更新中':'Cached data, updating in background',
  '失败':'Failed',
  '优先':'Priority',
  '弹性':'Flex',
  '未捕获重置时间':'Reset time not captured',
  '重置':'Reset',
  '天':'d',
  '小时':'h',
  '分':'m',
  '样本不足':'Insufficient sample',
  '缺价格':'No price',
  '模型价格已覆盖':'Model prices covered',
  '部分模型缺价格':'Some model prices missing',
  '占比':'Share',
  '占总':'Total share',
  '覆盖':'Covers',
  '个账号':'accounts',
  '总额':'Total',
  '等待窗口 2 额度快照':'Waiting for window 2 quota snapshots',
  '运行中':'Running',
  '已开启':'On',
  '已关闭':'Off',
  '模式':'Mode',
  '成功':'success',
  '失败':'failed',
  '跳过':'skipped',
  '默认关闭 · quota 查询不保证启动动态额度窗口':'Off by default · quota query does not guarantee starting a dynamic quota window',
  '显示':'Showing',
  '已加载':'loaded',
  '外部消耗':'External use',
  '触发 OK':'Trigger OK',
  '触发跳过':'Trigger skipped',
  '触发失败':'Trigger failed',
  '正常':'Healthy',
  '免费额度耗尽':'Free usage exhausted',
  '短期限流':'Temporary rate limit',
  '已禁用':'Disabled',
  '已过期':'Expired',
  '额度高':'High quota',
  '接近额度':'Near quota',
  '未使用':'Unused',
  '成功率低':'Low success',
  '余':'Remaining',
  '总':'Total',
  '已用':'Used',
  '按当前 ':'Based on current ',
  '窗口已用 Token、额度百分比和最近 quota trigger 快照实时估算':' window tokens, quota percentage, and recent quota trigger snapshots',
  '无窗口 Token':'No window tokens',
  '缓存命中':'Cache hits',
  '流':'Stream',
  '推理':'Reasoning',
  '当前没有 429 ban':'No active 429 bans',
  '等待 reset_at 自动放回':'Waiting for reset_at release',
  '429 等待 reset_at，401/402 需处理认证文件':'429 waits for reset_at; 401/402 need credential handling',
  '当前没有自动禁用':'No active auto-bans',
  '已停止使用，替换或删除 json 后解除':'Stopped. Replace or delete the JSON to release.',
  '当前没有失效 json':'No invalid JSON credentials',
  '当前没有认证失效':'No invalid credentials',
  '当前没有权限拒绝':'No permission denials',
  '免费额度':'Free usage',
	'套餐分布':'Tier distribution',
	'认证元数据识别':'Detected from auth metadata',
	'识别来源':'Detection source',
  '当前没有免费额度耗尽':'No free usage exhaustion',
  '当前没有短期限流':'No temporary rate limits',
  '更换或重新登录 xAI 认证文件后解除':'Clears after replacing or signing in to the xAI credential again',
  'xAI 权限拒绝，需检查账号权限或认证':'xAI denied access; check account permissions or credentials',
  'subscription:free-usage-exhausted，按 24 小时恢复':'subscription:free-usage-exhausted; recovers after 24 hours',
  '普通 429，仅短期退避后恢复':'Ordinary 429; recovers after a short cooldown',
  '需处理认证文件':'Credential action required',
  '按账号聚合 xAI usage：Token 消耗、缓存率、请求健康和 xAI 专属错误状态。':'xAI usage by account: tokens, cache rate, request health, and xAI-specific error states.',
  '未发现一号多卖迹象':'No shared-account signal found',
  '暂无账号':'No accounts',
  '暂无额度快照':'No quota snapshots',
  '次':'times',
  'Claude 账号池':'Claude pool',
  'Claude 账号池合计':'Claude pool total',
  '仅 Claude 账号池':'Claude pool only',
  'Claude 最近 30 条':'Latest 30 Claude requests',
  '按账号聚合 Claude 订阅 usage：Token 消耗、缓存率、请求健康，以及 5 小时 / 7 天额度和按 API 价、实际缓存价两档推算的金额。':'Claude subscription usage by account: tokens, cache rate, request health, and 5-hour / 7-day quota with amounts at API price and at the actual cache price.',
  '7 天额度估算':'7-day quota estimate',
  '7 天 / 额度预估':'7 days / quota estimate',
  '5 小时额度':'5-hour quota',
  '7 天额度':'7-day quota',
  '5 小时':'5 hours',
  '7 天':'7 days',
  '尚未采样':'Not sampled yet',
  '已重置，等待新读数':'Reset; waiting for a new reading',
  '暂无额度读数':'No quota reading yet',
  '等待 Claude 响应头里的 7 天额度':'Waiting for the 7-day quota in Claude response headers',
  'API 价 · 总额 ':'API price · total ',
  '实际缓存价采样中':'actual cache price still sampling',
  '实际缓存价':'Actual cache price',
  'API 价':'API price',
  '（API 价）':' (API price)',
  '本周期花费 ':'Cycle spend ',
  '按当前周期比值':'current-cycle ratio',
  '回归 ':'fit on ',
  '个变化点':' steps',
  '缓存命中 ':'Cache hits ',
  ' → 实际 ':' → actual ',
  ' / 百万':' / 1M',
  '可信度高':'high confidence',
  '可信度中':'medium confidence',
  '可信度低':'low confidence',
  '回归为负，按 0 计':'fit was negative; using 0',
  '额度消耗速度变为此前的 ':'Quota now burns at ',
  ' 倍 · 变化于 ':'× the earlier rate · changed ',
  '回归已去掉变化前的 ':'The fit leaves out the earlier ',
  '；此前缓存命中 ':'; earlier cache hits ',
  '其他来源 约 ':'Outside CPA ~',
  'CPA 没看到的用量，如订阅直连、claude.ai；按 API 价':'Usage CPA did not see, such as the subscription used directly or on claude.ai; at API price',
  '，实际缓存价 ':', at the actual cache price ',
  ' · 回归已跳过受其影响的 ':' · the fit skips the affected ',
  ' · 此前 ':' · earlier ',
  '采样中':'Sampling',
  '需要至少 6 个额度变化点':'Needs at least 6 utilization steps',
  ' 窗口 · ±':' window · ±',
  ' · 取自 ':' · from the ',
  ' 窗口 · ':' window · ',
  '本周期用量不足 1%':'Less than 1% used this cycle',
  '7 天额度余量':'7-day quota left',
  '额度变化点不足，继续采样':'Not enough utilization steps yet; still sampling',
  '缓存占比变化太小，暂时无法分离缓存价格':'Cache share has not varied enough to separate the cache price yet',
  '该窗口的计费范围未知，只显示百分比':'Unknown scope; percentage only',
  '缺少重置时间，无法估算':'No reset time; cannot estimate'
};
Object.assign(i18nEn,{'每百万 Token 基础单价：输入 / 输出':'Base USD per million tokens: input / output','缓存读取':'Cache read','暂无匹配单价':'No matched rate','缺少图像计价数据':'Image billing data unavailable','缺少语音计价数据':'Audio billing data unavailable','OpenAI 兼容':'OpenAI compatible','首页':'Home','历史用量':'Usage history','账号反代':'Account pools','AI 提供商':'AI providers','账号池':'pool','账号可用':'accounts available','全部可用':'All available','次失败':'failed','次请求':'requests','本期暂无请求':'No requests in this period','无失败请求':'No failed requests','已停用':'Disabled','等待加载':'Awaiting registration','状态未知':'Unknown status','系统提示':'System notices','没有匹配的账号文件':'No matching credential files','账号文件清单读取不完整':'Credential inventory incomplete','接入点配置读取不完整':'Endpoint configuration incomplete','无法读取宿主状态，账号可用数待确认':'Host status unavailable; availability unconfirmed','数据库恢复后，较早的用量和预算可能不完整':'Database recovered; earlier usage and budgets may be incomplete','尚未发现账号文件或 AI 接入点。可在 CPA 的认证文件或 AI 提供商页面添加。':'No account files or AI endpoints found. Add one in CPA under Auth Files or AI Providers.'});
Object.assign(i18nEn,{'宿主会话':'Host session','上游错误码':'Upstream error code','本页同一会话使用多个凭据':'Session seen on multiple credentials on this page'});
const translatedPhrases=Object.entries(i18nEn).sort((left,right)=>right[0].length-left[0].length);
function tr(text){
  const source=String(text??'');
  if(currentLang!=='en')return source;
  if(i18nEn[source])return i18nEn[source];
  let out=source;
  const exact=(zh,en)=>{out=out.split(zh).join(en)};
  if(!/[\u3400-\u9fff]/.test(source))return source;
  translatedPhrases.forEach(pair=>exact(pair[0],pair[1]));
  [
    ['成功率 ','Success '],['缓存率 ','Cache rate '],['占总 ','total share '],['占 ','share '],
	['已选 ','Selected '],[' · 文件 ',' · files '],[' · 运行时 ',' · runtime '],[' · 历史 ',' · legacy '],[' · 共 ',' · total '],
	['处理完成：','Complete: '],['已删除 ','deleted '],['，原本不存在 ',', already absent '],['，替换文件已保留 ',', replacement kept '],['，临时禁用 ',', temporarily disabled '],['，已经解除 ',', already resolved '],['，不可处理 ',', unprocessable '],['，失败 ',', failed '],
    ['占比 ','share '],['覆盖 ','Covers '],[' 个 xAI 401 失效账号',' xAI accounts with invalid credentials'],[' 个 xAI 403 权限拒绝账号',' xAI accounts with permission denials'],
    [' 个 xAI 429 等待恢复账号',' xAI accounts waiting for 429 recovery'],[' 个 xAI 异常账号',' xAI accounts with errors'],
    [' 个自动禁用账号',' auto-banned accounts'],[' 个接入点',' endpoints'],[' 个账号',' accounts'],['总额 ','total '],['模式 ','mode '],
    ['成功 ','success '],['失败 ','failed '],['跳过','skipped'],['最近 ','Recent '],
    ['显示 ','Showing '],['，已加载 ',', loaded '],['已加载 ','loaded '],
    ['外部消耗 ','external use '],['本地 ','local '],['输入 ','input '],['输出 ','output '],
    ['缓存 ↓ ','cache ↓ '],['推理 ','reasoning '],['余 ','remaining '],['总 ','total '],['已用 ','used '],
    ['耗时 ','latency '],['慢首包 ','slow TTFT '],['慢TTFT ','slow TTFT '],['首包 ','TTFT '],['慢请求 ','slow req '],
    ['失败 ','failed '],['次',' times'],['天','d'],['小时','h'],['分','m'],['窗口：','Window: '],
    ['数据库：','DB: '],['更新时间：','Updated: '],['请填写备用 CPA 管理密钥后刷新。','Enter the fallback CPA management key and refresh.'],
    ['备用管理密钥不正确，已清除临时保存值。','Fallback management key is incorrect. The temporary value was cleared.'],
    ['将写入 ','Will write '],[' 个 Codex 认证文件。',' Codex auth files.'],['预览失败：','Preview failed: '],
    ['批量写入失败：','Batch write failed: '],['正在写入：成功 ','Writing: success '],[' / 失败 ',' / failed '],
    [' / 总计 ',' / total '],['批量写入完成：成功 ','Batch write complete: success '],['解除成功：','Release succeeded: '],
    [' 个，失败 ',' files, failed '],[' 个，跳过 ',' released, skipped '],[' 个，未找到 ',', not found '],[' 个。',' files.']
  ].forEach(pair=>exact(pair[0],pair[1]));
  return out;
}
function applyLocale(){
  const root=document.documentElement;
  const previous=root.lang;
  root.lang=currentLang==='en'?'en':'zh-CN';
  if(currentLang!=='en'&&previous!=='en')return;
  translateNode(document.body);
}
function translateNode(root){
  const walk=document.createTreeWalker(root,NodeFilter.SHOW_TEXT,{acceptNode:n=>n.nodeValue.trim()?NodeFilter.FILTER_ACCEPT:NodeFilter.FILTER_REJECT});
  const nodes=[];
  while(walk.nextNode())nodes.push(walk.currentNode);
  nodes.forEach(n=>{if(n.parentElement&&(['SCRIPT','STYLE'].includes(n.parentElement.tagName)||n.parentElement.closest('[data-no-i18n]')))return;if(!n.__i18nSource)n.__i18nSource=n.nodeValue;n.nodeValue=tr(n.__i18nSource)});
  root.querySelectorAll('[placeholder],[aria-label],[title]').forEach(el=>{
    if(el.closest('[data-no-i18n]'))return;
    ['placeholder','aria-label','title'].forEach(attr=>{
      if(!el.hasAttribute(attr))return;
      const key='__i18n_'+attr;
      if(!el[key])el[key]=el.getAttribute(attr);
      el.setAttribute(attr,tr(el[key]));
    });
  });
}
function refreshLanguage(force=false){
  const next=effectiveLanguage();
  if(!force&&next===currentLang)return;
  currentLang=next;
  syncLanguageControl();
  if(homeData||lastData)switchPage(activePage);else applyLocale();
}
function applyHostTheme(){
  const root=document.documentElement;
  const sources=[document.documentElement,document.body];
  let hostLooksDark=false, hostLooksLight=false;
  try{
    if(window.parent&&window.parent!==window&&window.parent.document){
      sources.unshift(window.parent.document.documentElement,window.parent.document.body);
      const p=window.parent.document.documentElement;
      const theme=(p.getAttribute('data-theme')||p.getAttribute('class')||'').toLowerCase();
      hostLooksDark=theme.includes('dark')||theme.includes('black');
      hostLooksLight=theme.includes('light')||theme.includes('white');
    }
  }catch(e){}
  const pick=(names)=>{for(const el of sources){if(!el)continue;const cs=getComputedStyle(el);for(const n of names){const v=normalizeColor(cs.getPropertyValue(n));if(v)return v;}}return ''};
  const set=(name,names)=>{const v=pick(names);if(v)root.style.setProperty(name,v)};
  const bgNames=['--bg-primary','--cpa-bg','--background','--color-background','--body-bg','--el-bg-color-page','--ant-color-bg-layout'];
  const hostBg=pick(bgNames);
  const prefersDark=(()=>{try{return matchMedia('(prefers-color-scheme:dark)').matches}catch(e){return false}})();
  const dark=hostLooksDark||(!hostLooksLight&&(isDarkColor(hostBg)||(!hostBg&&prefersDark)));
  root.dataset.hostTheme=dark?'dark':'light';
  set('--host-canvas',['--bg-primary']);
  set('--host-panel',['--bg-secondary']);
  set('--host-line',['--border-color']);
  set('--host-text',['--text-primary']);
  set('--host-muted',['--text-secondary']);
  set('--cpa-primary',['--cpa-primary','--primary','--color-primary','--el-color-primary','--ant-color-primary','--primary-color']);
  set('--cpa-info',['--cpa-info','--info','--color-info','--el-color-info','--ant-color-info']);
  set('--cpa-success',['--cpa-success','--success','--color-success','--el-color-success','--ant-color-success']);
  set('--cpa-warning',['--cpa-warning','--warning','--color-warning','--el-color-warning','--ant-color-warning']);
  set('--cpa-danger',['--cpa-danger','--destructive','--danger','--color-destructive','--el-color-danger','--ant-color-error']);
  set('--cpa-accent',['--cpa-accent','--accent','--color-accent','--ring','--color-ring']);
}
function observeHostTheme(){
  const rerun=()=>applyHostTheme();
  try{matchMedia('(prefers-color-scheme:dark)').addEventListener('change',rerun)}catch(e){}
  try{
    if(window.parent&&window.parent!==window&&window.parent.document){
      const target=window.parent.document.documentElement;
      new MutationObserver(rerun).observe(target,{attributes:true,attributeFilter:['class','style','data-theme']});
    }
  }catch(e){}
}
function normalizeColor(raw){
  let v=String(raw||'').trim();
  if(!v)return '';
  if(/^#|^rgb|^hsl|^oklch|^color\(/i.test(v))return v;
  if(/^-?\d+(\.\d+)?\s+\d+(\.\d+)?%\s+\d+(\.\d+)?%/.test(v))return 'hsl('+v+')';
  return '';
}
function isDarkColor(v){
  v=String(v||'').trim().toLowerCase();
  let r,g,b;
  if(v[0]==='#'){
    if(v.length===4){r=parseInt(v[1]+v[1],16);g=parseInt(v[2]+v[2],16);b=parseInt(v[3]+v[3],16)}
    else if(v.length>=7){r=parseInt(v.slice(1,3),16);g=parseInt(v.slice(3,5),16);b=parseInt(v.slice(5,7),16)}
  }else{
    const m=v.match(/rgba?\((\d+)[,\s]+(\d+)[,\s]+(\d+)/);
    if(m){r=+m[1];g=+m[2];b=+m[3]}
  }
  if([r,g,b].some(x=>Number.isNaN(x)||x===undefined))return false;
  return (r*0.2126+g*0.7152+b*0.0722)<96;
}
function fmt(n){return Number(n||0).toLocaleString()}
function compact(n){n=Number(n||0); if(n>=1e9)return(n/1e9).toFixed(2)+'B'; if(n>=1e6)return(n/1e6).toFixed(2)+'M'; if(n>=1e3)return(n/1e3).toFixed(1)+'K'; return String(Math.round(n))}
function money(n){n=Number(n||0); return new Intl.NumberFormat('en-US',{style:'currency',currency:'USD',minimumFractionDigits:n<1?4:2,maximumFractionDigits:n<1?4:2}).format(n).replace(/^US\$/,'$')}
function ratio(part,total){return total>0?part/total*100:0}
function cacheTokens(r){
  const cached=Number(r.cached_tokens||0),read=Number(r.cache_read_tokens||0),creation=Number(r.cache_creation_tokens||0);
  return Math.max(cached-read-creation,0)+read;
}
function cacheWriteTokens(r){return Math.max(0,Number(r.cache_creation_tokens||0))}
function cacheInputIncludesDetails(r){
  const provider=(String(r.provider||'')+' '+String(r.model||'')).toLowerCase();
  if(provider.includes('claude')||provider.includes('anthropic'))return false;
  const cached=cacheTokens(r)+cacheWriteTokens(r),input=Math.max(0,Number(r.input_tokens||0)),output=Math.max(0,Number(r.output_tokens||0)),total=Math.max(0,Number(r.total_tokens||0));
  return !(total>0&&cached>0&&total-input-output>=cached);
}
function cacheInputTotal(r){const input=Math.max(0,Number(r.input_tokens||0)),cache=cacheTokens(r)+cacheWriteTokens(r);return cacheInputIncludesDetails(r)?Math.max(input,cache):input+cache}
function cacheRate(r){return ratio(cacheTokens(r),cacheInputTotal(r))}
function pct(v){return v===undefined||v===null||v===''?'—':Number(v).toFixed(1)+'%'}
function esc(v){return String(v??'').replace(/[&<>"']/g,s=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[s]))}
function td(v,cls='',col=''){return '<td class="'+cls+'"'+(col?' data-col="'+esc(col)+'"':'')+'>'+v+'</td>'}
function colorForPct(v){v=Number(v||0); return v>=90?'var(--red)':v>=70?'var(--orange)':'var(--blue)'}
function health(v){v=Number(v||0); return v>=90?'danger':v>=70?'warn':'ok'}
function successRate(r){return ratio((r.requests||0)-(r.failed||0),r.requests||0)}
function resetText(ts){if(!ts)return '未捕获重置时间'; const n=Number(ts); const ms=n>1e12?n:n*1000; const d=new Date(ms); return isNaN(d.getTime())?'未捕获重置时间':'重置 '+d.toLocaleString()}
function duration(sec){sec=Math.max(0,Number(sec||0)); const d=Math.floor(sec/86400), h=Math.floor(sec%86400/3600), m=Math.floor(sec%3600/60); return d?d+'天 '+h+'小时':h?h+'小时 '+m+'分':m+'分'}
function isInvalidAuthBan(r){const w=String(r&&r.window||'').toLowerCase();const code=Number(r&&r.last_status_code);return w==='401'||w==='403'||code===401||code===403}
function isWorkspaceDeactivatedBan(r){return String(r&&r.window||'').toLowerCase()==='402'||Number(r&&r.last_status_code)===402}
function is429Autoban(r){const w=String(r&&r.window||'').toLowerCase();const code=Number(r&&r.last_status_code);if(w==='401'||w==='402'||w==='403'||code===401||code===402||code===403)return false;return code===429||['429','5h','primary','7d','week','secondary'].includes(w)}
function isPermanentAuthBan(r){return isInvalidAuthBan(r)||isWorkspaceDeactivatedBan(r)}
function autobanResetText(r){return isWorkspaceDeactivatedBan(r)?'删除或替换认证文件后解除':isInvalidAuthBan(r)?'重新登录后解除':(r.reset_at_text||'-')}
function autobanRemainingText(r){return isPermanentAuthBan(r)?'需处理':duration(r.seconds_remaining)}
function fmtLatencyMs(ms){ms=Number(ms||0); if(!ms)return '—'; if(ms>=1000)return (ms/1000).toFixed(1)+'s'; return Math.round(ms)+'ms'}
function latencyTone(ms){ms=Number(ms||0); return ms>=12000?'slow':ms>0?'fast':''}
function reliableThroughputSample(r){const latency=Number(r.latency_ms||0),ttft=Number(r.ttft_ms||0),ms=Math.max(latency,ttft),out=Number(r.output_tokens||0); return out>0&&ms>=1000&&!(latency===ttft&&out>=1000&&ms<5000)}
function throughput(r){const ms=Math.max(Number(r.latency_ms||0),Number(r.ttft_ms||0)); const out=Number(r.output_tokens||0); return reliableThroughputSample(r)?Math.round(out/(ms/1000))+' t/s':'-'}
function avgThroughput(v){v=Number(v||0); return v>0?v.toFixed(v>=10?1:2)+' t/s':'-'}
function perfTone(r){
  const slow=Number(r.slow_requests||0)+Number(r.slow_ttft_requests||0);
  const failRate=ratio(r.failed||0,r.requests||0);
  const latency=Number(r.avg_latency_ms||0);
  const ttft=Number(r.avg_ttft_ms||0);
  if(slow>0||failRate>=5||latency>=12000||ttft>=3000)return 'danger';
  if(failRate>=1||latency>=6000||ttft>=1500)return 'warn';
  return 'ok';
}
function perfCell(r,compactRow=false){
  const tone=perfTone(r);
  const title='耗时 '+fmtLatencyMs(r.avg_latency_ms)+' · 首包 '+fmtLatencyMs(r.avg_ttft_ms)+' · 输出 '+avgThroughput(r.output_tokens_per_second)+' · 慢请求 '+fmt(r.slow_requests||0)+' / 慢首包 '+fmt(r.slow_ttft_requests||0);
  if(compactRow)return '<span class="metric-stack" title="'+esc(title)+'"><b class="'+tone+'">'+fmtLatencyMs(r.avg_latency_ms)+'</b><span>首包 '+fmtLatencyMs(r.avg_ttft_ms)+' · '+avgThroughput(r.output_tokens_per_second)+'</span></span>';
  return '<span class="metric-stack" title="'+esc(title)+'"><b class="'+tone+'">'+fmtLatencyMs(r.avg_latency_ms)+'</b><span>首包 '+fmtLatencyMs(r.avg_ttft_ms)+'</span><span>'+avgThroughput(r.output_tokens_per_second)+'</span></span>';
}
function tierText(v){v=String(v||'').trim(); if(!v)return ''; const lower=v.toLowerCase(); if(lower==='default'||lower==='standard')return ''; if(lower==='priority')return '优先'; if(lower==='flex')return '弹性'; return v}
function requestStatusText(r){
 const labels={cancelled:'客户端取消',unknown:'失败状态未知',legacy_599:'旧 599 · 来源未区分'};
 return [labels[r.failure_category]?tr(labels[r.failure_category]):(r.failed?tr('失败')+' '+(r.status_code||'—'):'HTTP '+(r.status_code||200)),r.execution?.after_first_token?tr('首 Token 后失败'):''].filter(Boolean).join(' · ');
}
function summaryWindowCacheKey(win){return String(win||'24h')+'|2000'}
function showCachedSummaryForWindow(win){
  if(activePage==='overview'||homePool())return false;
  const cached=summaryWindowCache.get(summaryWindowCacheKey(win));
  const st=document.getElementById('status');
  if(cached){
    lastData=cached;
    renderAll();
    st.textContent=tr('正在更新当前窗口...');
    return true;
  }
  if(lastData)st.textContent=tr('正在更新当前窗口...');
  return false;
}
function summaryStatusText(data){
  const stamp=new Date(data.generated_at);
  let text=tr('更新时间：')+(Number.isNaN(stamp.getTime())?data.generated_at:stamp.toLocaleTimeString(currentLang==='en'?'en-GB':'zh-CN',{hour12:false}));
  document.getElementById('status').title=data.db_path||'';
  const pre=data.precompute||{};
  if(pre.stale)text+=' · '+tr('缓存数据，后台更新中');
  return text;
}
function scheduleStaleSummaryRefresh(win){
  clearTimeout(summaryStaleRefreshTimer);
  summaryStaleRefreshTimer=setTimeout(()=>{if(!document.hidden&&document.getElementById('window').value===win&&!loading)load(true,false,{keepExisting:true,abortPrevious:true})},2500);
}
async function load(forceRefresh=false,syncRefresh=false,options={}){
  const key=managementKey(),win=document.getElementById('window').value;
  if(loading && summaryAbortController && !summaryAbortController.signal.aborted &&
    summaryAbortController.page===activePage && summaryAbortController.win===win && summaryAbortController.key===key)return;
  if(summaryAbortController)summaryAbortController.abort();
  const controller=new AbortController();
  Object.assign(controller,{page:activePage,win,key});
  summaryAbortController=controller;
  loading=true;
  if(key)safeStorageSet(safeSessionStorage(),'cpa_token_usage_key',key);
  const st=document.getElementById('status'); st.textContent=lastData&&options.keepExisting?tr('正在更新当前窗口...'):tr('加载中...');
  try{
    const data=await fetchSummary(win,key,forceRefresh,syncRefresh,controller.signal);
    if(controller!==summaryAbortController||keyEl.value!==key)return;
    if(rememberKeyEl.checked)safeStorageSet(safeLocalStorage(),deviceKey,key);
    if(activePage==='overview'||homePool()){
      if(activePage==='overview')homeData=data;else fileData=data;
      switchPage(activePage);st.textContent=summaryStatusText(data);return data;
    }
    lastData=data;
    summaryWindowCache.set(summaryWindowCacheKey(win),data);
    renderAll();
    if(isClaudePool())loadClaudeQuota(key,forceRefresh);
    st.textContent=summaryStatusText(lastData);
    if(lastData.precompute&&lastData.precompute.stale)scheduleStaleSummaryRefresh(win);
    return data;
  }catch(e){if(controller===summaryAbortController&&e.name!=='AbortError')st.textContent=tr('失败')+': '+tr(e.message);return null}
  finally{if(controller===summaryAbortController){loading=false;summaryAbortController=null}}
}
async function fetchSummary(win,key,forceRefresh=false,syncRefresh=false,signal=null){
  const view=activePage==='overview'?'&view=overview':homePool()?'&view=pool&pool='+encodeURIComponent(homePool().name):'';
  const url='?window='+encodeURIComponent(win)+view+'&limit=2000'+(forceRefresh?'&refresh=1':'')+(syncRefresh?'&sync=1':'');
  if(!key){showFallbackKeyInput();throw new Error('请填写备用 CPA 管理密钥后刷新。')}
  keyEl.classList.remove('on');
  const res=await fetch(managementApi+url,{headers:{Authorization:'Bearer '+key,Accept:'application/json'},signal});
  if(!res.ok){
    const body=await res.text();
    if(res.status===401)rejectManagementKey(key);
    throw new Error('HTTP '+res.status+' '+body+(res.status===401?' | '+tr('备用管理密钥不正确，已清除临时保存值。'):''));
  }
  const data=await res.json(); data._source='management'; return data;
}
function isXAIPool(){return activePage==='xai'}
function xaiStateLabel(state){return state==='unauthorized'?'401 失效':state==='forbidden'?'403 拒绝':state==='free_usage_exhausted'?'免费额度耗尽':state==='rate_limited'?'短期限流':state||'-'}
function isClaudePool(){return activePage==='claude'}
// Claude subscription quota comes from the claude-quota route; join it onto the
// account rows by the same login key the backend uses (source, then index, then id).
function claudeQuotaKey(r){return firstText(r&&r.source,r&&r.auth_index,r&&r.auth_id).trim().toLowerCase()}
function claudeQuotaWindowOf(r,name){const q=r&&r.claude_quota;return q&&(q.windows||[]).find(w=>w.window===name)||null}
function claudePoolAccounts(rows){
  const quotas=(claudeQuotaData&&claudeQuotaData.accounts)||[];
  return (rows||[]).map(r=>{
    const quota=quotas.find(q=>q.account===claudeQuotaKey(r));
    if(!quota)return r;
    const out=Object.assign({},r,{claude_quota:quota});
    const five=claudeQuotaWindowOf(out,'5h'), week=claudeQuotaWindowOf(out,'7d');
    if(five){out.primary_used_percent=five.reset_passed?0:five.utilization;out.primary_reset_at=five.reset_at}
    if(week){out.secondary_used_percent=week.reset_passed?0:week.utilization;out.secondary_reset_at=week.reset_at}
    return out;
  });
}
function poolAccounts(data,name){return (name==='xai'?data.xai_accounts:name==='claude'?data.claude_accounts:data.accounts)||[]}
function poolData(source){
  const data=source||lastData||{};
  if(isClaudePool())return {totals:data.claude_totals||{},accounts:claudePoolAccounts(data.claude_accounts),models:data.claude_models||[],trend:data.claude_trend||[],recent:data.claude_recent||[],autobans:[],provider:'claude'};
  if(!isXAIPool())return {totals:data.totals||{},accounts:data.accounts||[],models:data.models||[],trend:data.trend||[],recent:data.recent||[],autobans:data.autobans||[],forbidden_auths:data.forbidden_auths||[],quota_trigger:data.quota_trigger||{},provider:'codex'};
  const states=(data.xai_states||[]).map(r=>Object.assign({},r,{window:xaiStateLabel(r.state),banned_at_text:r.observed_at_text,reset_at_text:r.reset_at_text}));
  return {totals:data.xai_totals||{},accounts:data.xai_accounts||[],models:data.xai_models||[],trend:data.xai_trend||[],recent:data.xai_recent||[],autobans:states,provider:'xai'};
}
function renderAll(){
  renderOpenManagementModals();
  switchPage(activePage);
}
async function loadClaudeQuota(key,refresh=false){
  if(!key)return;
  try{
    const res=await fetch(managementClaudeQuotaApi+(refresh?'?refresh=1':''),{headers:{Authorization:'Bearer '+key,Accept:'application/json'}});
    if(!res.ok)throw new Error('HTTP '+res.status);
    claudeQuotaData=await res.json();
  }catch(e){if(window.console)console.error(e);return}
  // A broken quota payload must not stop the rest of the dashboard from rendering.
  try{if(lastData&&isClaudePool()){renderPoolPage(lastData);applyLocale()}}catch(e){if(window.console)console.error(e)}
}
function claudeQuotaReasonText(reason,points){
  if(reason==='insufficient_usage')return '本周期用量不足 1%';
  if(reason==='insufficient_points')return '额度变化点不足，继续采样（'+fmt(points)+' / 6）';
  if(reason==='fit_failed')return '缓存占比变化太小，暂时无法分离缓存价格';
  return reason||'—';
}
function claudeQuotaNoteText(note){
  if(note==='unscoped_window')return '该窗口的计费范围未知，只显示百分比';
  if(note==='no_reset_header')return '缺少重置时间，无法估算';
  return note||'';
}
function claudeQuotaBar(label,w){
  if(!w)return '<span class="metric-stack"><b class="muted">-</b><span>尚未采样</span></span>';
  const used=w.reset_passed?0:Number(w.utilization||0), width=Math.min(100,used);
  const reset=w.reset_passed?'已重置，等待新读数':resetText(w.reset_at);
  return '<div class="quota-compact" title="'+esc(reset)+'"><span>'+esc(label)+'</span><div class="bar"><span style="--color:'+colorForPct(width)+';width:'+width.toFixed(1)+'%"></span></div><b class="'+health(width)+'">'+esc(pct(used))+'</b></div>';
}
function claudeTierLine(name,tier,w){
  if(!tier||!tier.available)return '<span class="muted">'+esc(name+'：'+claudeQuotaReasonText(tier&&tier.reason,w.points))+'</span>';
  const how=tier.method==='ratio'?'按当前周期比值':'回归 '+fmt(tier.points)+' 个变化点';
  const title='本周期花费 '+money(tier.cycle_cost_usd)+' · '+how;
  return '<span title="'+esc(title)+'">'+esc(name+' 余 '+money(tier.remaining_usd)+' / 总 '+money(tier.limit_usd)+(tier.limit_usd_se>0?' ±'+money(tier.limit_usd_se):''))+'</span>';
}
function claudeCacheLine(w){
  const f=w.fitted||{};
  if(!f.available)return '';
  const conf={high:'可信度高',medium:'可信度中',low:'可信度低'}[f.confidence]||'';
  const title=(w.models||[]).map(m=>m.model+' API '+money(m.api_cache_read_per_m)+' → 实际 '+money(m.fitted_cache_read_per_m)+' / 百万').join('\n');
  const from=f.cache_price_from?' · 取自 '+f.cache_price_from+' 窗口':'';
  return '<span title="'+esc(title)+'">'+esc('缓存命中 '+(f.cache_price_ratio*100).toFixed(0)+'% × API 价 ±'+(f.cache_price_ratio_se*100).toFixed(0)+'%'+from+' · '+conf+(f.clamped?' · 回归为负，按 0 计':''))+'</span>';
}
function claudeChangeLine(w){
  const c=w.change;
  if(!c)return '';
  const before=c.previous_cache_price_ratio!=null?'；此前缓存命中 '+(c.previous_cache_price_ratio*100).toFixed(0)+'% × API 价':'';
  const title='回归已去掉变化前的 '+fmt(c.dropped_points)+' 个变化点'+before;
  return '<span class="warn" title="'+esc(title)+'">'+esc('额度消耗速度变为此前的 '+Number(c.rate_ratio||0).toFixed(2)+' 倍 · 变化于 '+new Date(c.at*1000).toLocaleString())+'</span>';
}
// Usage outside CPA shows once it reaches the 1% the utilization is reported in.
function claudeOtherLine(w){
  const api=w.api||{};
  if(!api.available||!(api.other_usd>=api.limit_usd/100))return '';
  const fitted=w.fitted&&w.fitted.available?'，实际缓存价 '+money(w.fitted.other_usd):'';
  const skipped=w.screened_steps>0?' · 回归已跳过受其影响的 '+fmt(w.screened_steps)+' 个变化点':'';
  const title='CPA 没看到的用量，如订阅直连、claude.ai；按 API 价'+fitted+skipped;
  return '<span title="'+esc(title)+'">'+esc('其他来源 约 '+money(api.other_usd)+' · 占比 '+pct(ratio(api.other_usd,api.limit_usd*Number(w.utilization||0)/100)))+'</span>';
}
function claudeWindowCell(r,name,label){
  const w=claudeQuotaWindowOf(r,name);
  if(!w)return claudeQuotaBar(label,null);
  if(!w.estimated)return '<div class="metric-stack">'+claudeQuotaBar(label,w)+'<span class="muted">'+esc(claudeQuotaNoteText(w.note))+'</span></div>';
  return '<div class="metric-stack">'+claudeQuotaBar(label,w)+claudeTierLine('API 价',w.api,w)+claudeTierLine('实际缓存价',w.fitted,w)+claudeOtherLine(w)+claudeCacheLine(w)+claudeChangeLine(w)+'</div>';
}
function claudeQuotaCardText(accounts){
  const seen=new Set(); let n=0,fitN=0,apiRemain=0,apiTotal=0,fitRemain=0,fitTotal=0;
  (accounts||[]).forEach(r=>{
    const q=r.claude_quota; if(!q||seen.has(q.account))return; seen.add(q.account);
    const w=claudeQuotaWindowOf(r,'7d'); if(!w||!w.api||!w.api.available)return;
    n++; apiRemain+=w.api.remaining_usd; apiTotal+=w.api.limit_usd;
    if(w.fitted&&w.fitted.available){fitN++;fitRemain+=w.fitted.remaining_usd;fitTotal+=w.fitted.limit_usd}
  });
  if(!n)return {value:'-',sub:'等待 Claude 响应头里的 7 天额度'};
  return {remaining:true,value:money(apiRemain),sub:'API 价 · 总额 '+money(apiTotal)+(fitN===n?' · 实际缓存价 余 '+money(fitRemain)+' / '+money(fitTotal):' · 实际缓存价采样中')};
}
function renderOpenManagementModals(){
  if(!invalidAuthModal.hidden)renderInvalidAuthModal();
  if(!workspaceDeactivatedModal.hidden)renderWorkspaceDeactivatedModal();
  if(!autobanReleaseModal.hidden)renderAutobanReleaseModal();
}
function renderPoolPage(source){
  const data=poolData(source); const t=data.totals||{}; const total=t.total_tokens||0; const okReq=(t.requests||0)-(t.failed||0);
  renderPoolLabels(data);
 const inventory=homeData?.pools?.find(p=>poolTarget(p.name)===data.provider);
 const claudeCard=data.provider==='claude'?claudeQuotaCardText(data.accounts):null;
 document.getElementById('pool-availability').textContent=inventory?(inventory.states.unknown?'—':fmt(inventory.states.available||0))+' / '+fmt(inventory.total):'—';
 document.getElementById('pool-quota-note').textContent=claudeCard?(claudeCard.remaining?tr('7 天额度余量')+' '+claudeCard.value:tr('暂无额度观测')):t.secondary_quota_estimated_accounts?tr('窗口额度余量')+' '+quotaValue(t.secondary_quota_remaining_estimate):tr('暂无额度观测');
  document.getElementById('m-requests').textContent=fmt(t.requests);
  document.getElementById('m-success').textContent='成功率 '+pct(ratio(okReq,t.requests));
  document.getElementById('m-total').textContent=compact(total);
  document.getElementById('m-cost').textContent=money(t.cost_usd);
  document.getElementById('m-cost-sub').textContent=costNote(t);
  document.getElementById('m-input').textContent=compact(t.input_tokens);
  document.getElementById('m-input-share').textContent='占比 '+pct(ratio(t.input_tokens,total));
  document.getElementById('m-output').textContent=compact(t.output_tokens);
  document.getElementById('m-output-share').textContent='占比 '+pct(ratio(t.output_tokens,total));
  const cache=cacheTokens(t);
  document.getElementById('m-cache').textContent=compact(cache);
  document.getElementById('m-cache-share').textContent='缓存率 '+pct(cacheRate(t))+' · 占总 '+pct(ratio(cache,total));
  document.getElementById('m-429').textContent=fmt(t.rate_limited);
  document.getElementById('m-bans').textContent=fmt(data.autobans.length);
  document.getElementById('m-accounts').textContent=fmt((data.accounts||[]).length);
  if(claudeCard){
    document.getElementById('m-7d-remaining').textContent=claudeCard.value;
    document.getElementById('m-7d-remaining-sub').textContent=claudeCard.sub;
    document.getElementById('m-7d-remaining-sub').title=claudeCard.sub;
  }else{
  document.getElementById('m-7d-remaining-sub').removeAttribute('title');
  document.getElementById('m-7d-remaining').textContent=quotaValue(t.secondary_quota_remaining_estimate);
  document.getElementById('m-7d-remaining-sub').textContent=(t.secondary_quota_estimated_accounts||0)>0?'覆盖 '+fmt(t.secondary_quota_estimated_accounts)+' 个账号 · 总额 '+quotaValue(t.secondary_quota_total_estimate):'等待窗口 2 额度快照';
  }
  const qt=(source&&source.quota_trigger)||{};
  document.getElementById('m-trigger').textContent=qt.enabled?(qt.running?'运行中':'已开启'):'已关闭';
  document.getElementById('m-trigger-sub').textContent=qt.enabled?('模式 '+(qt.mode||'quota')+' · '+(qt.interval_minutes||10)+'m · 成功 '+fmt(qt.last_success||0)+' / 失败 '+fmt(qt.last_failed||0)+' / 跳过 '+fmt(qt.last_skipped||0)):'默认关闭 · quota 查询不保证启动动态额度窗口';
  const top=data.accounts[0]?.total_tokens||0;
  document.getElementById('m-topshare').textContent=pct(ratio(top,total));
  document.getElementById('m-latency').textContent=fmtLatencyMs(t.avg_latency_ms);
  document.getElementById('m-latency-sub').textContent='慢请求 '+fmt(t.slow_requests||0);
  document.getElementById('m-ttft').textContent=fmtLatencyMs(t.avg_ttft_ms);
  document.getElementById('m-ttft-sub').textContent='慢首包 '+fmt(t.slow_ttft_requests||0);
  document.getElementById('m-throughput').textContent=avgThroughput(t.output_tokens_per_second);
  renderTrend('trend',data.trend,(source||lastData)?.trend_coverage?.[data.provider]);
  renderTokenMix('token-mix',t);
  renderInsights(data);
  renderAutobans(data.autobans);
  renderAccounts();
  renderModels('models',data.models);
  renderRecent('recent',data.recent,data.provider==='xai'?'xai':'codex');
}
function renderPoolLabels(data){
  const xai=data.provider==='xai', claude=data.provider==='claude';
  document.getElementById('m-total-sub').textContent=claude?'Claude 账号池合计':xai?'xAI 账号池合计':'Codex 账号池合计';
  document.getElementById('m-429-sub').textContent=xai?'免费额度耗尽 / 短期限流':'限流/额度打满';
  document.getElementById('m-bans-label').textContent=xai?'不可用状态':'自动禁用';
  document.getElementById('m-bans-sub').textContent=xai?'401 / 403 / xAI 429':'Codex 429 Auto Ban';
  document.getElementById('m-bans').closest('.metric').hidden=claude;
  document.getElementById('m-quota-card').hidden=xai;
  document.getElementById('m-quota-card').querySelector('.label').textContent=claude?'7 天额度估算':'窗口 2 额度估算';
  document.getElementById('m-trigger-card').hidden=xai||claude;
  const modelMini=document.getElementById('models').closest('.section').querySelector('.mini'); if(modelMini)modelMini.textContent=claude?'仅 Claude 账号池':xai?'仅 xAI 账号池':'仅 Codex 账号池';
  const recentMini=document.getElementById('recent').closest('.section').querySelector('.mini'); if(recentMini)recentMini.textContent=claude?'Claude 最近 30 条':xai?'xAI 最近 30 条':'Codex 最近 30 条';
  const stateSection=document.getElementById('autobans').closest('.section');
  stateSection.hidden=claude;
  const stateTitle=stateSection.querySelector('h2 span:first-child'); const stateMini=stateSection.querySelector('h2 .mini');
  if(stateTitle)stateTitle.textContent=xai?'xAI 账号状态':'自动禁用状态';
  if(stateMini)stateMini.textContent=xai?'401/403 更换认证后解除，免费额度耗尽按 24 小时恢复，普通 429 短期退避':'429 按 reset_at 恢复，401/402 处理认证文件后解除';
  const accountHeads=document.querySelectorAll('.account-table thead th');
  if(accountHeads[6])accountHeads[6].textContent=claude?'5 小时':xai?'错误状态':'窗口 1';
  if(accountHeads[7])accountHeads[7].textContent=claude?'7 天 / 额度预估':xai?'恢复时间':'窗口 2 / 额度预估';
  const quotaToggle=document.querySelector('#account-columns input[data-col="quota5h"]');
  // Replace the node: applyLocale caches each text node's source, so editing it in place gets reverted.
  if(quotaToggle&&quotaToggle.parentElement.lastChild)quotaToggle.parentElement.lastChild.replaceWith(document.createTextNode(claude?'5 小时':xai?'错误':'窗口 1'));
	document.getElementById('invalid-auth-card').disabled=false;
	document.getElementById('workspace-deactivated-card').disabled=false;
	document.getElementById('autoban-release-card').disabled=false;
  document.getElementById('invalid-auth-card').querySelector('span').textContent=xai?'401 失效':'401 失效';
  document.getElementById('workspace-deactivated-card').querySelector('span').textContent=xai?'403 拒绝':'402 工作区';
  document.getElementById('autoban-release-card').querySelector('span').textContent=xai?'429 状态':'429 禁用';
  ['invalid-auth-card','workspace-deactivated-card','autoban-release-card'].forEach(id=>{document.getElementById(id).hidden=claude});
  document.getElementById('account-external-use').parentElement.hidden=xai||claude;
  document.getElementById('account-trigger-failed').parentElement.hidden=xai||claude;
  document.getElementById('account-quota-hot').parentElement.hidden=xai;
  const sort=document.getElementById('account-sort');
  Array.from(sort.options).forEach(option=>{option.hidden=xai&&['quotaRemain','quotaTotal','workspace','external','trigger','quota'].includes(option.value)||claude&&['quotaRemain','quotaTotal','invalid','workspace','external','trigger'].includes(option.value)});
  if((xai||claude)&&sort.selectedOptions[0]&&sort.selectedOptions[0].hidden)sort.value='tokens';
}
function renderProviderPage(data){
  const t=data.provider_totals||{}; const total=t.total_tokens||0; const okReq=(t.requests||0)-(t.failed||0);
  document.getElementById('pm-requests').textContent=fmt(t.requests);
  document.getElementById('pm-success').textContent='成功率 '+pct(ratio(okReq,t.requests));
  document.getElementById('pm-total').textContent=compact(total);
  document.getElementById('pm-cost').textContent=money(t.cost_usd);
  document.getElementById('pm-cost-sub').textContent=costNote(t);
  document.getElementById('pm-input').textContent=compact(t.input_tokens);
  document.getElementById('pm-input-share').textContent='占比 '+pct(ratio(t.input_tokens,total));
  document.getElementById('pm-output').textContent=compact(t.output_tokens);
  document.getElementById('pm-output-share').textContent='占比 '+pct(ratio(t.output_tokens,total));
  const cache=cacheTokens(t);
  document.getElementById('pm-cache').textContent=compact(cache);
  document.getElementById('pm-cache-share').textContent='缓存率 '+pct(cacheRate(t))+' · 占总 '+pct(ratio(cache,total));
  document.getElementById('pm-429').textContent=fmt(t.rate_limited);
  document.getElementById('pm-providers').textContent=fmt((data.providers||[]).length);
  document.getElementById('pm-models').textContent=fmt((data.provider_models||[]).length);
  const top=(data.providers||[])[0]?.total_tokens||0;
  document.getElementById('pm-topshare').textContent=pct(ratio(top,total));
  document.getElementById('pm-latency').textContent=fmtLatencyMs(t.avg_latency_ms);
  document.getElementById('pm-latency-sub').textContent='慢请求 '+fmt(t.slow_requests||0);
  document.getElementById('pm-ttft').textContent=fmtLatencyMs(t.avg_ttft_ms);
  document.getElementById('pm-ttft-sub').textContent='慢首包 '+fmt(t.slow_ttft_requests||0);
  document.getElementById('pm-throughput').textContent=avgThroughput(t.output_tokens_per_second);
  renderTokenMix('provider-token-mix',t);
  renderTrend('provider-trend',data.provider_trend||[],data.trend_coverage?.other);
  renderProviders(data.providers||[],total);
  renderKeySummaries(data.key_summaries||[]);
  renderModels('provider-models',data.provider_models||[]);
  renderRecent('provider-recent',(data.provider_recent||[]).slice(0,30),'provider');
}
function providerEquals(row,name){return row.provider===name}
function providerQuotaWindowPresentation(window,now,requests){
  if(!window||window.used_percent==null)return {value:tr(requests>0?'额度未被观测到':'当前统计窗口暂无请求'),detail:'',expired:false};
  const reset=Number(window.reset_at||0),observed=Number(window.observed_at||0);
  const expiry=Number(window.expires_at||reset||(observed>0?observed+86400:0));
  const expired=expiry>0&&expiry<=now;
  const detail=[observed>0?tr('观测时间')+' '+new Date(observed*1000).toLocaleString():'',tr(resetText(reset))];
  detail.unshift(tr(expired?'额度快照已过期':'有效'));
  return {value:pct(window.used_percent),detail:detail.filter(Boolean).join(' · '),expired};
}
function renderProviderQuota(data,name,id){
  const members=historicalDetail?[name]:activeProviderReport?.report?.members||[];
  const quotas=(data.provider_quotas||[]).filter(row=>members.includes(row.provider));
  const panel=document.getElementById(id+'-quota');
  panel.hidden=!quotas.length;
  const windows=document.getElementById(id+'-quota-windows');
  windows.innerHTML='';
  if(!quotas.length)return;
  const now=Date.now()/1000;
  const displayTime=stamp=>stamp?new Date(stamp*1000).toLocaleString():'—';
  windows.innerHTML=quotas.map(quota=>'<div class="metric"><strong>'+esc(quota.provider)+'</strong><br>'+esc(tr('最近请求'))+' '+esc(displayTime(quota.last_request_at))+'<br>'+esc(tr('最近有效额度观测'))+' '+esc(displayTime(quota.last_observed_at))+'</div>'+[['primary','主额度窗口'],['secondary','次额度窗口']].map(([slot,label])=>{
    const current=(data.providers||[]).find(row=>providerEquals(row,quota.provider));
    const entry=providerQuotaWindowPresentation(quota[slot],now,current&&current.requests);
    return '<div class="metric" style="--accent:var(--cyan)"><div class="label">'+esc(tr(label))+'</div><div class="'+(entry.expired?'sub':'value')+'">'+esc(entry.value)+'</div><div class="sub">'+esc(entry.detail)+'</div></div>';
  }).join('')).join('');
}
function renderSingleProviderPage(data,name){
  const id=providerID(name);
  const p=historicalDetail?(data.providers||[]).find(r=>providerEquals(r,name))||{}:activeProviderReport?.report?.metrics;
  if(!p)return;
  const total=p.total_tokens||0;
  const okReq=(p.requests||0)-(p.failed||0);
  const set=(suffix,value)=>{const el=document.getElementById(id+suffix);if(el)el.textContent=value};
  set('-requests',fmt(p.requests));
  set('-success',fmt(p.failed||0)+' '+tr('次失败'));set('-success-value',p.requests?pct(ratio(okReq,p.requests)):'—');
  set('-total',compact(total));
  set('-cost',money(p.cost_usd));
  set('-cost-sub',costNote(p));
  set('-input',compact(p.input_tokens));
  set('-input-share','占比 '+pct(ratio(p.input_tokens,total)));
  set('-output',compact(p.output_tokens));
  set('-output-share','占比 '+pct(ratio(p.output_tokens,total)));
  const cache=cacheTokens(p);
  set('-cache',compact(cache));
  set('-cache-share','缓存率 '+pct(cacheRate(p))+' · 占总 '+pct(ratio(cache,total)));
  set('-429',fmt(p.rate_limited));
  set('-models-count',fmt(p.models));
  set('-latency',fmtLatencyMs(p.avg_latency_ms));
  set('-latency-sub','慢请求 '+fmt(p.slow_requests||0));
  set('-ttft',fmtLatencyMs(p.avg_ttft_ms));
  set('-ttft-sub','慢首包 '+fmt(p.slow_ttft_requests||0));
  set('-throughput',avgThroughput(p.output_tokens_per_second));
  renderTokenMix(id+'-mix',p);
  renderProviderQuota(data,name,id);
}
async function loadActiveProviderReport(force=false){
  const name=endpointName()||historicalDetail;
  const provider=name?{provider:name}:null;
  if(!provider)return;
  const window=document.getElementById('window').value;
  if(!activeProviderReport||activeProviderReport.provider!==provider.provider||activeProviderReport.window!==window){
    if(activeProviderReport&&activeProviderReport.controller)activeProviderReport.controller.abort();
    activeProviderReport={provider:provider.provider,window,modelPage:1,recentPage:1,report:null,loaded:0,controller:null};
  }
  const state=activeProviderReport;
  renderProviderReport(state);
  if(!force&&(state.controller||Date.now()-state.loaded<14000))return;
  if(state.controller)state.controller.abort();
  const controller=new AbortController();
  state.controller=controller;
  setProviderReportStatus(state,'正在加载供应商报表...');
  const params=new URLSearchParams({provider:state.provider,window:state.window,model_page:state.modelPage,recent_page:state.recentPage,recent_status:state.category||(failedReportProvider===state.provider?'failed':'all')});
  if(!historicalDetail)params.set('view','module');
  try{
    const response=await fetch(providerReportApi+'?'+params,{headers:{Authorization:'Bearer '+managementKey(),Accept:'application/json'},signal:controller.signal});
    if(!response.ok)throw new Error(String(response.status));
    const report=await response.json();
    if(state!==activeProviderReport||controller!==state.controller)return;
    state.report=report;
    state.loaded=Date.now();
    renderProviderReport(state);
    if(scrollToFailures){scrollToFailures=false;document.getElementById(providerID(name)+'-recent-filter')?.scrollIntoView({block:'center'})}
    setProviderReportStatus(state,'');
    applyLocale();
  }catch(error){
    if(error.name!=='AbortError'&&controller===state.controller)setProviderReportStatus(state,'供应商报表加载失败');
  }finally{
    if(controller===state.controller)state.controller=null;
  }
}
function setProviderReportStatus(state,message){
  state.message=message;
  const target=document.getElementById(providerID(state.provider)+'-report-status');
  if(target)target.textContent=tr(message);
}
function renderProviderReport(state){
  const report=state.report;
  const id=providerID(state.provider);
  const edit=document.getElementById(id+'-edit-budget');
  if(!edit)return;
  setProviderReportStatus(state,state.message||'');
  edit.disabled=!report||providerBudgetSaving;
  edit.onclick=()=>editProviderBudget(state);
  if(!report)return;
  if(lastData)renderSingleProviderPage(lastData,state.provider);
  const toggle=document.getElementById(id+'-recent-filter');
  toggle.textContent=tr(failedReportProvider===state.provider?'仅失败 · 显示全部':'全部请求 · 只看失败');
  toggle.onclick=()=>{state.category='';failedReportProvider=failedReportProvider===state.provider?'':state.provider;state.recentPage=1;loadActiveProviderReport(true)};
  const kind=document.getElementById(id+'-failure-kind');
  kind.value=state.category||'';
  kind.onchange=()=>{state.category=kind.value;failedReportProvider=kind.value?state.provider:'';state.recentPage=1;loadActiveProviderReport(true)};
  const pending=document.getElementById(id+'-pending'),totals=report.totals;
  document.getElementById(id+'-cost').textContent=money(totals.cost_usd-totals.legacy_usd);
  document.getElementById(id+'-cost-sub').textContent=tr('旧版估算')+' '+money(totals.legacy_usd||0);
  pending.hidden=!totals.pending_requests;
  pending.querySelector('summary').textContent=fmt(totals.pending_requests)+' '+tr('笔待计价')+' · '+fmt(totals.unpriced_tokens)+' Token';
  const reasons={no_quote:'无适用报价',incomplete_rate:'缺少适用的分项费率',failed_missing_usage:'失败且缺计量，费用待确认',missing_usage:'缺少计量数据',legacy_pending:'旧版估算缺价'};
  const groups=(report.pending||[]).map(g=>{
   const label=tr(reasons[g.reason]||g.reason);
   return '<li><button class="rate-link" type="button" data-focus="'+esc(JSON.stringify(['pending',state.provider,g.model,g.reason]))+'" data-model="'+esc(g.model)+'" data-endpoint="'+esc(state.provider)+'" data-status="'+esc(label)+'">'+esc(g.model)+'</button> · '+esc(label)+' · '+fmt(g.requests)+' '+esc(tr('笔请求'))+' · '+fmt(g.tokens)+' Token</li>';
  }).join('');
  const detail=pending.querySelector('.section-body');
  const markup='<p>'+esc(tr('所查价格目录'))+' · '+esc(report.catalog==='custom'?tr('自定义价格目录'):report.catalog)+' · '+esc(tr('最近检查'))+' '+esc(rateDate(report.last_price_check))+'</p><ul>'+groups+'</ul>';
  if(detail.innerHTML!==markup)detail.innerHTML=markup;
  const budget=report.budget||{};
  const budgetLabels={not_configured:'未设置预算',invalid_config:'预算配置无效',warning:'接近预算',over:'达到或超过预算',under:'预算内',incomplete:'估算不完整'};
  const budgetText=budget.limit_usd>0?money(budget.cost_usd)+' / '+money(budget.limit_usd):tr(budgetLabels[budget.status]);
  const details=[budget.month,money(budget.cost_usd-budget.legacy_usd)+' '+tr('已计价'),money(budget.legacy_usd||0)+' '+tr('旧版估算'),fmt(budget.pending_requests)+' '+tr('笔待计价'),budget.limit_usd>0?tr(budgetLabels[budget.status]):'',budget.unpriced_tokens>0&&budget.status!=='incomplete'?tr('估算不完整'):'',tr('仅估算，不是实际上游账单')].filter(Boolean).join(' · ');
  const card=(label,value,detail='',tone='')=>'<div class="metric"><div class="label">'+esc(label)+'</div><div class="value '+tone+'">'+esc(value)+'</div><div class="sub">'+esc(detail)+'</div></div>';
  const statusLabels={ok:'成功','401':'HTTP 401','402':'HTTP 402','403':'HTTP 403','429':'HTTP 429','5xx':'HTTP 5xx',cancelled:'客户端取消',unknown:'失败状态未知',legacy_599:'旧 599 · 来源未区分',other:'其他状态'};
  document.getElementById(id+'-report-cards').innerHTML=card(tr('共享月预算'),budgetText,details,budget.status==='over'?'bad':budget.status==='warning'?'warn':'')+Object.keys(statusLabels).filter(s=>!['cancelled','unknown','legacy_599'].includes(s)||report.statuses[s]>0).map(status=>card(tr(statusLabels[status]),fmt((report.statuses||{})[status]))).join('');
  document.getElementById(id+'-trend-range').textContent=[report.trend_start,report.trend_end].filter(Boolean).join(' — ')+(report.trend_truncated?' · '+tr('仅显示最近 240 个时间桶，全期总计见上方'):'');
  document.getElementById(id+'-report-trend').innerHTML=(report.trend||[]).slice().reverse().map(point=>'<tr><td>'+esc(point.bucket)+'</td><td>'+fmt(point.requests)+'</td><td>'+compact(point.total_tokens)+'</td><td>'+esc(money(point.cost_usd))+'</td><td>'+compact(point.unpriced_tokens)+'</td></tr>').join('')||'<tr><td colspan="5">'+esc(tr('暂无趋势数据'))+'</td></tr>';
  renderModels(id+'-models',report.models||[]);
  renderRecent(id+'-recent',report.recent||[],'provider');
  const pages=document.getElementById(id+'-report-pages');
  pages.replaceChildren();
  for(const [field,label,number,more] of [['modelPage','模型排行',report.model_page,report.more_models],['recentPage','最近请求',report.recent_page,report.more_recent]]){
    const group=document.createElement('span');
    group.textContent=tr(label)+' · '+number+' ';
    for(const [delta,caption,enabled] of [[-1,'上一页',number>1],[1,'下一页',more]]){
      const button=document.createElement('button');
      button.type='button';button.textContent=tr(caption);button.disabled=!enabled;
      button.onclick=()=>{state[field]=number+delta;loadActiveProviderReport(true)};
      group.append(button);
    }
    pages.append(group);
  }
}
async function editProviderBudget(state){
  if(providerBudgetSaving||!state.report)return;
  const previous=Number(state.report.budget.limit_usd)||0;
  const input=prompt(tr('共享月预算（USD，留空删除；仅提示）'),previous?String(previous):'');
  if(input===null)return;
  const amount=Number(input.trim());
  if(input.trim()&&(!/^\d+(\.\d{1,2})?$/.test(input.trim())||!Number.isFinite(amount)||amount<=0||amount>1e9)){setProviderReportStatus(state,'预算金额无效');return}
  providerBudgetSaving=true;
  renderProviderReport(state);
  const headers={Authorization:'Bearer '+managementKey(),Accept:'application/json'};
  try{
    const current=await fetch(providerBudgetConfigApi,{headers,cache:'no-store'});
    if(!current.ok)throw new Error();
    const config=await current.json();
    const field='provider_budget_usd.'+state.provider;
    const currentLimit=config[field]??(config.provider_budgets_usd||{})[state.provider];
    if((Number(currentLimit)||0)!==previous){setProviderReportStatus(state,'其他管理员已更新此预算，请刷新后重试');return}
    const update=await fetch(providerBudgetConfigApi,{method:'PATCH',headers:{...headers,'Content-Type':'application/json'},body:JSON.stringify({[field]:amount})});
    if(!update.ok)throw new Error();
    setProviderReportStatus(state,'共享预算已保存，稍后生效');
    if(activeProviderReport===state)setTimeout(()=>{if(activeProviderReport===state)loadActiveProviderReport(true)},1200);
  }catch(error){setProviderReportStatus(state,'共享预算保存失败')}
  finally{providerBudgetSaving=false;renderProviderReport(state)}
}
function renderTokenMix(target,t){
  const total=t.total_tokens||0;
  const rows=[
    ['输入 Token',t.input_tokens,'var(--cyan)'],
    ['输出 Token',t.output_tokens,'var(--violet)'],
    ['推理 Token',t.reasoning_tokens,'var(--blue)'],
    ['缓存命中',cacheTokens(t),'var(--orange)']
  ];
  document.getElementById(target).innerHTML=rows.map(r=>'<div class="mix-row"><div>'+r[0]+'</div><div class="bar"><span style="--color:'+r[2]+';width:'+Math.min(100,ratio(r[1],total)).toFixed(1)+'%"></span></div><div class="num">'+compact(r[1])+'</div></div>').join('');
}
function renderTrend(target,points,coverage){
  const range=document.getElementById(target+'-coverage');
  range.textContent=[coverage?.start,coverage?.end].filter(Boolean).join(' — ')+(coverage?.truncated?' · '+tr('仅显示最近 240 个时间桶，全期总计见上方'):'');
  range.hidden=!range.textContent;
  const svg=document.getElementById(target);
  const w=Math.max(240,Math.round(svg.getBoundingClientRect().width)),h=svg.clientHeight||206,pad=42;
  svg.setAttribute('viewBox','0 0 '+w+' '+h);
  svg.setAttribute('role','img');
  svg.setAttribute('aria-label',tr('用量趋势')+' · '+range.textContent);
  if(!points.length){svg.innerHTML='<text x="50%" y="50%" text-anchor="middle" fill="currentColor">暂无趋势数据</text>';return}
  const maxReq=Math.max(1,...points.map(p=>p.requests||0)); const maxTok=Math.max(1,...points.map(p=>p.total_tokens||0),...points.map(p=>p.output_tokens||0));
  const pointX=i=>pad+(w-pad*2)*(points.length===1?0:i/(points.length-1));
  const pointY=(p,key,max)=>h-pad-(h-pad*2)*((p[key]||0)/max);
  const path=(key,max)=>points.map((p,i)=>{const x=pointX(i); const y=pointY(p,key,max); return (i?'L':'M')+x.toFixed(1)+' '+y.toFixed(1)}).join(' ');
  const area=path('total_tokens',maxTok)+' L '+(w-pad)+' '+(h-pad)+' L '+pad+' '+(h-pad)+' Z';
  const ticks=[0,.25,.5,.75,1].map(v=>'<line x1="'+pad+'" x2="'+(w-pad)+'" y1="'+(h-pad-(h-pad*2)*v).toFixed(1)+'" y2="'+(h-pad-(h-pad*2)*v).toFixed(1)+'" stroke="var(--line)" stroke-dasharray="3 5"/>').join('');
  const yLabels=[0,.5,1].map(v=>{
    const y=(h-pad-(h-pad*2)*v).toFixed(1);
    return '<text x="'+(pad-5)+'" y="'+y+'" text-anchor="end" dominant-baseline="middle" fill="var(--blue)" font-size="10">'+esc(compact(Math.round(v*maxReq)))+'</text>'+
      '<text x="'+(w-pad+3)+'" y="'+y+'" dominant-baseline="middle" fill="var(--muted)" font-size="10">'+esc(compact(Math.round(v*maxTok)))+'</text>';
  }).join('');
  svg.innerHTML=ticks+yLabels+'<path d="'+area+'" fill="var(--cyan)" opacity=".10"/><path d="'+path('requests',maxReq)+'" fill="none" stroke="var(--blue)" stroke-width="3"/><path d="'+path('total_tokens',maxTok)+'" fill="none" stroke="var(--cyan)" stroke-width="3"/><path d="'+path('output_tokens',maxTok)+'" fill="none" stroke="var(--orange)" stroke-width="3"/><text x="'+pad+'" y="'+(h-8)+'" fill="var(--muted)" font-size="12">'+esc(points[0].bucket)+'</text><text x="'+(w-pad)+'" y="'+(h-8)+'" text-anchor="end" fill="var(--muted)" font-size="12">'+esc(points[points.length-1].bucket)+'</text>'+
    '<g class="trend-tooltip" style="display:none"><line class="trend-guide" x1="0" x2="0" y1="'+pad+'" y2="'+(h-pad)+'"/><circle class="trend-dot trend-dot-req" r="4" fill="var(--blue)"/><circle class="trend-dot trend-dot-total" r="4" fill="var(--cyan)"/><circle class="trend-dot trend-dot-output" r="4" fill="var(--orange)"/><g class="trend-tip"><rect class="trend-tip-box" width="168" height="82" rx="7"/><text class="trend-tip-title" x="10" y="18"></text><text class="trend-tip-line trend-tip-req" x="10" y="38"></text><text class="trend-tip-line trend-tip-total" x="10" y="56"></text><text class="trend-tip-line trend-tip-output" x="10" y="74"></text></g></g><rect class="trend-hit" x="'+pad+'" y="'+pad+'" width="'+(w-pad*2)+'" height="'+(h-pad*2)+'"/>';
  bindTrendTooltip(svg,points,{w,h,pad,maxReq,maxTok,pointX,pointY});
}
// Only the two persistent charts need resize handling. Ignore hidden tabs and unchanged widths.
const chartResize=new ResizeObserver(entries=>{
  for(const {target,contentRect} of entries){
    if(!lastData||contentRect.width<=0||Math.round(contentRect.width)===target.viewBox.baseVal.width)continue;
    const scope=target.id==='provider-trend'?'other':isXAIPool()?'xai':isClaudePool()?'claude':'codex';
    const rows=scope==='other'?lastData.provider_trend:scope==='xai'?lastData.xai_trend:scope==='claude'?lastData.claude_trend:lastData.trend;
    renderTrend(target.id,rows||[],lastData.trend_coverage?.[scope]);
  }
});
chartResize.observe(document.getElementById('trend'));
chartResize.observe(document.getElementById('provider-trend'));
function bindTrendTooltip(svg,points,cfg){
  const tip=svg.querySelector('.trend-tooltip'); const hit=svg.querySelector('.trend-hit');
  if(!tip||!hit)return;
  const guide=tip.querySelector('.trend-guide'); const reqDot=tip.querySelector('.trend-dot-req'); const totalDot=tip.querySelector('.trend-dot-total'); const outputDot=tip.querySelector('.trend-dot-output');
  const title=tip.querySelector('.trend-tip-title'); const req=tip.querySelector('.trend-tip-req'); const total=tip.querySelector('.trend-tip-total'); const output=tip.querySelector('.trend-tip-output'); const box=tip.querySelector('.trend-tip');
  const hide=()=>{tip.style.display='none'};
  hit.onmouseleave=hide; hit.onmousemove=e=>{
    const rect=svg.getBoundingClientRect();
    const svgX=(e.clientX-rect.left)/Math.max(1,rect.width)*cfg.w;
    const rel=(svgX-cfg.pad)/Math.max(1,cfg.w-cfg.pad*2);
    const idx=Math.max(0,Math.min(points.length-1,Math.round(rel*(points.length-1))));
    const p=points[idx]||{}; const x=cfg.pointX(idx);
    const yReq=cfg.pointY(p,'requests',cfg.maxReq), yTotal=cfg.pointY(p,'total_tokens',cfg.maxTok), yOutput=cfg.pointY(p,'output_tokens',cfg.maxTok);
    guide.setAttribute('x1',x.toFixed(1)); guide.setAttribute('x2',x.toFixed(1));
    reqDot.setAttribute('cx',x.toFixed(1)); reqDot.setAttribute('cy',yReq.toFixed(1));
    totalDot.setAttribute('cx',x.toFixed(1)); totalDot.setAttribute('cy',yTotal.toFixed(1));
    outputDot.setAttribute('cx',x.toFixed(1)); outputDot.setAttribute('cy',yOutput.toFixed(1));
    title.textContent=p.bucket||'-';
    req.textContent='请求 '+fmt(p.requests||0);
    total.textContent='总 Token '+compact(p.total_tokens||0);
    output.textContent='输出 Token '+compact(p.output_tokens||0);
    const boxX=Math.min(cfg.w-cfg.pad-168,Math.max(cfg.pad,x+12));
    const boxY=Math.max(10,Math.min(cfg.h-cfg.pad-84,Math.min(yReq,yTotal,yOutput)-42));
    box.setAttribute('transform','translate('+boxX.toFixed(1)+' '+boxY.toFixed(1)+')');
    tip.style.display='block';
  };
}
function renderAccounts(){
  const data=poolData(); const total=(data.totals||{}).total_tokens||0; const q=(document.getElementById('account-filter').value||'').toLowerCase(); const sort=document.getElementById('account-sort').value;
  let rows=(data.accounts||[]).filter(r=>(r.auth_index+' '+r.auth_id+' '+r.source+' '+r.provider+' '+r.email+' '+r.name+' '+r.auth_file+' '+r.chatgpt_account_id+' '+r.plan_type+' '+r.xai_tier+' '+r.xai_tier_source+' '+r.invalid_auth_reason+' '+r.workspace_deactivated_reason+' '+r.xai_state+' '+r.xai_state_reason+' '+r.external_use_reason+' '+r.quota_trigger_status+' '+r.quota_trigger_error).toLowerCase().includes(q));
  rows.sort((a,b)=>sort==='cost'?(b.cost_usd||0)-(a.cost_usd||0):sort==='quotaRemain'?quotaRemainingSortValue(a)-quotaRemainingSortValue(b):sort==='quotaTotal'?quotaTotalSortValue(b)-quotaTotalSortValue(a):sort==='latency'?(b.avg_latency_ms||0)-(a.avg_latency_ms||0):sort==='invalid'?(Number(!!b.invalid_auth&&is401InvalidAuthRow(b))-Number(!!a.invalid_auth&&is401InvalidAuthRow(a)))||Date.parse(b.invalid_auth_at||0)-Date.parse(a.invalid_auth_at||0):sort==='workspace'?(Number(!!b.workspace_deactivated)-Number(!!a.workspace_deactivated))||Date.parse(b.workspace_deactivated_at||0)-Date.parse(a.workspace_deactivated_at||0):sort==='external'?(Number(!!b.external_use_suspected)-Number(!!a.external_use_suspected))||((b.external_use_delta_percent||0)-(a.external_use_delta_percent||0)):sort==='trigger'?triggerSortScore(b)-triggerSortScore(a):sort==='quota'?maxQuota(b)-maxQuota(a):sort==='cache'?cacheRate(b)-cacheRate(a):sort==='429'?(b.rate_limited||0)-(a.rate_limited||0):sort==='success'?successRate(a)-successRate(b):sort==='recent'?Date.parse(b.last_seen||0)-Date.parse(a.last_seen||0):(b.total_tokens||0)-(a.total_tokens||0));
  const allCount=(data.accounts||[]).length;
  const pages=Math.max(1,Math.ceil(rows.length/accountPageSize));
  accountPage=Math.max(1,Math.min(accountPage,pages));
  const start=(accountPage-1)*accountPageSize;
  const pageRows=rows.slice(start,start+accountPageSize);
  const externalCount=rows.filter(r=>r.external_use_suspected).length;
  const allInvalidRows=invalidAuthRows();
  const allWorkspaceRows=workspaceDeactivatedRows();
  const invalidCount=allInvalidRows.length;
  const workspaceDeactivatedCount=allWorkspaceRows.length;
  const active429Count=autobanReleaseRows().length;
  const triggerFailed=rows.filter(r=>r.quota_trigger_status&&r.quota_trigger_status!=='success'&&r.quota_trigger_status!=='skipped').length;
  const riskCount=rows.filter(r=>findBan(r)||r.invalid_auth||r.workspace_deactivated||r.xai_state||r.external_use_suspected||r.disabled||r.expired||r.waiting_runtime_load||triggerRisk(r)||maxQuota(r)>=90||((r.requests||0)>0&&successRate(r)<80)).length;
  const quotaHot=[...rows].sort((a,b)=>maxQuota(b)-maxQuota(a))[0];
  const lowCache=[...rows].filter(r=>(r.input_tokens||0)>0).sort((a,b)=>cacheRate(a)-cacheRate(b))[0];
  const authDiag=lastData&&lastData.diagnostics&&lastData.diagnostics.codex_auth||{};
  const schedulerDiag=lastData&&lastData.diagnostics&&lastData.diagnostics.scheduler||{};
  const sourceHint=Number(authDiag.waiting_runtime_load||0)>0?(' · '+fmt(authDiag.waiting_runtime_load)+' 个等待 CPA 加载'):Number(authDiag.other_providers||0)>0?(' · '+fmt(authDiag.other_providers)+' 个其他 Provider 未纳入 Codex 池'):'';
  const schedulerHint=schedulerDiag.candidate_pool_stale?(' · 警告：CPA 候选缺少 '+fmt(schedulerDiag.missing_healthy_accounts||0)+' 个健康账号'):'';
  document.getElementById('account-scope').textContent='显示 '+(rows.length?start+1:0)+'-'+Math.min(start+pageRows.length,rows.length)+' / '+rows.length+'，已加载 '+allCount+' 个账号'+sourceHint+schedulerHint;
  document.getElementById('account-loaded').textContent=fmt(rows.length)+' / '+fmt(allCount);
  document.getElementById('account-cost-total').textContent=money(rows.reduce((sum,r)=>sum+Number(r.cost_usd||0),0));
  document.getElementById('account-risk').textContent=fmt(riskCount);
  document.getElementById('account-invalid-auth').textContent=fmt(invalidCount);
  const invalidCard=document.getElementById('invalid-auth-card');
  invalidCard.classList.toggle('has-invalid',invalidCount>0);
  invalidCard.title=isXAIPool()?(invalidCount+' 个 xAI 401 失效账号'):(invalidCount?('点击管理 '+invalidCount+' 个 401 失效账号'):'当前没有 401 失效账号，点击查看');
  document.getElementById('account-invalid-auth-hint').textContent=isXAIPool()?(invalidCount?tr('已停用'):tr('无 401')):(invalidCount?tr('点击处理'):tr('无 401'));
  document.getElementById('account-workspace-deactivated').textContent=fmt(workspaceDeactivatedCount);
  const workspaceCard=document.getElementById('workspace-deactivated-card');
  workspaceCard.classList.toggle('has-invalid',workspaceDeactivatedCount>0);
  workspaceCard.title=isXAIPool()?(workspaceDeactivatedCount+' 个 xAI 403 权限拒绝账号'):(workspaceDeactivatedCount?('点击管理 '+workspaceDeactivatedCount+' 个 402 工作区失效账号'):'当前没有 402 工作区失效账号，点击查看');
  document.getElementById('account-workspace-deactivated-hint').textContent=isXAIPool()?(workspaceDeactivatedCount?tr('已停用'):tr('无 403')):(workspaceDeactivatedCount?tr('点击处理'):tr('无 402'));
  document.getElementById('account-429-bans').textContent=fmt(active429Count);
  const autobanCard=document.getElementById('autoban-release-card');
  autobanCard.classList.toggle('has-invalid',active429Count>0);
  autobanCard.title=isXAIPool()?(active429Count+' 个 xAI 429 等待恢复账号'):(active429Count?('点击解除 '+active429Count+' 个 429 禁用账号'):'当前没有 429 禁用账号，点击查看');
  document.getElementById('account-429-bans-hint').textContent=isXAIPool()?(active429Count?tr('自动恢复'):tr('无 429')):(active429Count?tr('点击解除'):tr('无 429'));
  document.getElementById('account-external-use').textContent=fmt(externalCount);
  document.getElementById('account-trigger-failed').textContent=fmt(triggerFailed);
  document.getElementById('account-quota-hot').textContent=quotaHot?accountName(quotaHot)+' · '+pct(maxQuota(quotaHot)):'-';
  document.getElementById('account-cache-low').textContent=lowCache?accountName(lowCache)+' · '+pct(cacheRate(lowCache)):'-';
  document.getElementById('account-page-label').textContent=accountPage+' / '+pages;
  document.getElementById('account-prev').disabled=accountPage<=1;
  document.getElementById('account-next').disabled=accountPage>=pages;
  renderAccountTable(pageRows,total);
}
function findBan(r){
  const bans=poolData().autobans;
  return bans.find(b=>isCredentialStateBan(b)?sameStableAuthIdentity(b,r):sameAuthIdentity(b,r));
}
function isCredentialStateBan(r){const w=String(r&&r.window||'').toLowerCase();const code=Number(r&&r.last_status_code);return ['401','402','403'].includes(w)||[401,402,403].includes(code)}
function accountName(r){return r.email||r.source||r.name||r.auth_id||r.auth_file||r.auth_index||'unknown'}
function maxQuota(r){return Math.max(r.primary_used_percent||0,r.secondary_used_percent||0)}
function triggerRisk(r){return r.quota_trigger_status&&r.quota_trigger_status!=='success'&&r.quota_trigger_status!=='skipped'}
function triggerSortScore(r){return triggerRisk(r)?3:(r.quota_trigger_status==='skipped'?2:(r.quota_trigger_status==='success'?1:0))}
function accountStatus(r){
  const ban=findBan(r);
  if(r.xai_state)return '<span class="status-pill danger" title="'+esc(r.xai_state_reason||xaiStateLabel(r.xai_state))+'">'+esc(xaiStateLabel(r.xai_state))+'</span>';
  if(r.invalid_auth){const forbidden=Number(r.invalid_auth_status_code)===403;return '<span class="status-pill danger" title="'+esc(r.invalid_auth_reason||(forbidden?'403 forbidden':'401 unauthorized'))+'">'+(forbidden?'403 拒绝':'401 失效')+'</span>'}
  if(r.workspace_deactivated)return '<span class="status-pill danger" title="'+esc(r.workspace_deactivated_reason||'402 deactivated_workspace')+'">402 工作区</span>';
  if(ban)return '<span class="status-pill danger">自动禁用</span>';
	if(r.protection_token_demoted)return '<span class="status-pill warn" title="5 分钟 Token 已超过保护阈值，当前排在候选末尾。">Token 降级</span>';
  if(r.external_use_suspected)return '<span class="status-pill danger" title="'+esc(r.external_use_reason||'quota 上升但本地无明显使用')+'">疑似外部消耗</span>';
  if(triggerRisk(r))return '<span class="status-pill warn" title="'+esc(r.quota_trigger_error||'quota trigger failed')+'">触发异常</span>';
  if(r.disabled)return '<span class="status-pill warn">已禁用</span>';
  if(r.expired)return '<span class="status-pill warn">已过期</span>';
  if(r.waiting_runtime_load)return '<span class="status-pill warn" title="认证文件存在，但 CPA 尚未将其加载到运行时账号池。">等待 CPA 加载</span>';
  if(maxQuota(r)>=90)return '<span class="status-pill danger">额度高</span>';
  if(maxQuota(r)>=70)return '<span class="status-pill warn">接近额度</span>';
  if((r.requests||0)===0&&r.configured)return '<span class="status-pill warn">未使用</span>';
  if((r.requests||0)>0&&successRate(r)<80)return '<span class="status-pill warn">成功率低</span>';
  return '<span class="status-pill ok">正常</span>';
}
function renderAccountTable(rows,total){
  const body=document.getElementById('account-table');
  const expanded=new Set([...body.querySelectorAll('.account-identity[open]')].map(el=>el.dataset.identity));
  const focused=document.activeElement?.closest('.account-identity')?.dataset.identity;
  body.innerHTML=rows.map(r=>'<tr>'+
    td(accountIdentityCell(r),'account-cell')+
    td(metricStack(fmt(r.requests),'失败 '+fmt(r.failed||0)),'num')+
    td(accountSuccessCell(r),'num')+
    td(perfCell(r,true),'num','perf')+
    td(tokenCostStack(r,total),'num')+
    td(metricStack(pct(cacheRate(r)),compact(cacheTokens(r))),'num','cache')+
    td(isClaudePool()?claudeWindowCell(r,'5h','5h'):isXAIPool()?xaiAccountStateCell(r):quotaWindowCell(r,'primary'),'num','quota5h')+
    td(isClaudePool()?claudeWindowCell(r,'7d','7d'):isXAIPool()?xaiAccountResetCell(r):quotaWindow2Cell(r),'num')+
    td('<span class="'+((r.rate_limited||0)>0?'danger':'ok')+'">'+fmt(r.rate_limited||0)+'</span>','num')+
    td(esc(r.last_seen||'-'))+td(accountStatus(r),'','status')+
  '</tr>').join('') || '<tr><td colspan="11" class="muted">没有匹配的账号。</td></tr>';
  for(const el of body.querySelectorAll('.account-identity')){
    if(expanded.has(el.dataset.identity))el.open=true;
    if(el.dataset.identity===focused)el.querySelector('summary').focus({preventScroll:true});
  }
}
function xaiAccountStateCell(r){return r.xai_state?'<span class="metric-stack"><b class="danger">'+esc(xaiStateLabel(r.xai_state))+'</b><span>HTTP '+fmt(r.xai_last_status_code||0)+'</span></span>':'<span class="status-pill ok">正常</span>'}
function xaiAccountResetCell(r){if(!r.xai_state)return '<span class="muted">-</span>';const reset=firstText(r.xai_state_reset_at_text,r.xai_state==='unauthorized'||r.xai_state==='forbidden'?'更换认证后解除':'-');const remain=Number(r.xai_state_seconds_remaining);return '<span class="metric-stack"><b>'+esc(reset)+'</b><span>'+(remain>=0?esc(duration(remain)):'需处理认证文件')+'</span></span>'}
function accountIdentityCell(r){
  const name=accountName(r);
  const badges=['<span class="pill">'+esc(r.provider||'codex')+'</span>'];
  if(r.plan_type)badges.push('<span class="pill">'+esc(r.plan_type)+'</span>');
	if(isXAIPool()&&r.xai_tier){const tier=String(r.xai_tier).toLowerCase();const label=tier==='heavy'?'Heavy':tier==='super'?'Super':'Free';const detail=[r.xai_tier_source,r.xai_tier_detail].filter(Boolean).join(' · ');badges.push('<span class="pill tier-'+esc(tier)+'" title="'+esc(tr('识别来源')+': '+detail)+'">'+label+'</span>')}
	if(r.xai_state)badges.push('<span class="pill danger" title="'+esc(r.xai_state_reason||'')+'">'+esc(xaiStateLabel(r.xai_state))+'</span>');
	if(r.protection_concurrency_limit)badges.push('<span class="pill">在途 '+fmt(r.protection_in_flight||0)+' / '+fmt(r.protection_concurrency_limit)+'</span>');
	if(r.protection_token_limit)badges.push('<span class="pill'+(r.protection_token_demoted?' danger':'')+'">5m '+compact(r.protection_window_tokens||0)+' / '+compact(r.protection_token_limit)+'</span>');
	if(r.configured)badges.push('<span class="pill">已配置</span>');
	if(r.waiting_runtime_load)badges.push('<span class="pill warn" title="认证文件存在，但 CPA 尚未将其加载到运行时账号池。">等待 CPA 加载</span>');
	if(r.invalid_auth){const forbidden=Number(r.invalid_auth_status_code)===403;badges.push('<span class="pill danger" title="'+esc(r.invalid_auth_at||'')+'">'+(forbidden?'403 拒绝':'401 失效')+'</span>')}
  if(r.workspace_deactivated)badges.push('<span class="pill danger" title="'+esc(r.workspace_deactivated_at||'')+'">402 工作区</span>');
  if(r.external_use_suspected)badges.push('<span class="pill danger" title="'+esc(r.external_use_reason||'')+'">外部消耗 '+pct(r.external_use_delta_percent)+'</span>');
  if(r.quota_trigger_status)badges.push(triggerBadge(r));
  if(r.disabled)badges.push('<span class="pill">disabled</span>');
  if(r.expired)badges.push('<span class="pill">expired</span>');
  const accountId=firstText(r.chatgpt_account_id,'');
  const fileId=firstText(r.auth_file,r.auth_index,r.auth_id,'-');
  const id=accountId?('id '+accountId+' · '+fileId):fileId;
  const tier=firstText(r.xai_tier,r.plan_type);
  const identity=JSON.stringify([r.provider,r.auth_index,r.auth_file,r.auth_id]);
  return '<details class="account-identity" data-identity="'+esc(identity)+'"><summary title="'+esc(name)+'"><span class="account-name">'+esc(name)+'</span>'+(tier?'<span class="account-tier">'+esc(tier)+'</span>':'')+'</summary><div class="account-meta">'+badges.join('')+'<span class="account-id">'+esc(id)+'</span></div></details>';
}
function triggerBadge(r){
  const status=r.quota_trigger_status||'';
  const tone=status==='success'?'ok':status==='skipped'?'warn':'danger';
  const text=status==='success'?'触发 OK':status==='skipped'?'触发跳过':'触发失败';
  const detail=(r.quota_trigger_mode||'probe')+' · '+(r.quota_trigger_last_at||'-')+(r.quota_trigger_http_status?' · HTTP '+r.quota_trigger_http_status:'')+(r.quota_trigger_error?' · '+r.quota_trigger_error:'');
  return '<span class="pill '+tone+'" title="'+esc(detail)+'">'+text+'</span>';
}
function firstText(){for(const v of arguments){if(v!==undefined&&v!==null&&String(v).trim())return String(v)}return ''}
function metricStack(value,sub){return '<span class="metric-stack"><b>'+value+'</b><span>'+esc(sub)+'</span></span>'}
function tonePercent(value,tone){return '<span class="'+tone+'">'+pct(value)+'</span>'}
function accountSuccessCell(r){if((r.requests||0)===0)return '<span class="muted">-</span>'; const sr=successRate(r); return tonePercent(sr,sr>=95?'ok':sr>=80?'warn':'danger')}
function quotaRemainingSortValue(r){return Number(r.secondary_quota_total_estimate||0)>0?Number(r.secondary_quota_remaining_estimate||0):Number.MAX_SAFE_INTEGER}
function quotaTotalSortValue(r){return Number(r.secondary_quota_total_estimate||0)}
function quotaValue(v,allowZero=false){const n=Number(v||0);return n>0||allowZero?compact(n):'-'}
function quotaWindowPresence(r,prefix){return String(r&&r[prefix+'_quota_window_presence']||'').toLowerCase()}
function quotaWindowLabel(r,prefix){prefix=prefix||'secondary';const presence=quotaWindowPresence(r,prefix);if(presence==='absent')return '';const raw=firstText(r&&r[prefix+'_quota_window'],quotaWindowLabelFromSeconds(r&&r[prefix+'_quota_window_seconds']));if(raw==='month')return '月';if(raw==='week')return '7d';return raw}
function quotaWindowLabelFromSeconds(value){const seconds=Number(value||0);if(!Number.isFinite(seconds)||seconds<=0)return '';if(seconds>=4*3600&&seconds<=6*3600)return '5h';if(seconds>=6*86400&&seconds<=10*86400)return '7d';if(seconds>=25*86400&&seconds<=35*86400)return '月';if(seconds%86400===0)return (seconds/86400)+'d';if(seconds%3600===0)return (seconds/3600)+'h';return Math.round(seconds)+'s'}
function quotaWindowHasData(r,prefix){return quotaWindowPresence(r,prefix)==='present'||r&&r[prefix+'_used_percent']!=null||Number(r&&r[prefix+'_reset_at']||0)>0||Number(r&&r[prefix+'_window_tokens']||0)>0}
function quotaWindowMissingCell(r,prefix){const presence=quotaWindowPresence(r,prefix);if(presence==='absent')return '<span class="metric-stack"><b class="muted">无窗口</b><span>最近探测未上报</span></span>';if(!quotaWindowHasData(r,prefix))return '<span class="metric-stack"><b class="muted">-</b><span>尚未探测</span></span>';return ''}
function quotaWindowCell(r,prefix){const missing=quotaWindowMissingCell(r,prefix);if(missing)return missing;const label=quotaWindowLabel(r,prefix)||'窗口';return quotaCompact(label,r[prefix+'_used_percent'],r[prefix+'_window_tokens'],r[prefix+'_reset_at'])}
function quotaEstimateCell(r){
  const total=Number(r.secondary_quota_total_estimate||0), remaining=Number(r.secondary_quota_remaining_estimate||0);
  if(total<=0)return '<span class="muted">暂无 Token 容量</span>';
  const usedPct=ratio(total-remaining,total);
  const tone=usedPct>=90?'danger':usedPct>=70?'warn':'ok';
  return '<span class="metric-stack" title="按当前 '+(quotaWindowLabel(r,'secondary')||'动态')+' 窗口已用 Token、额度百分比和最近 quota trigger 快照实时估算"><span class="'+tone+'">余 '+quotaValue(remaining,true)+' / '+quotaValue(total)+'</span></span>';
}
function quotaWindow2Cell(r){const missing=quotaWindowMissingCell(r,'secondary');return missing||'<div class="metric-stack">'+quotaCompact(quotaWindowLabel(r,'secondary')||'窗口',r.secondary_used_percent,r.secondary_window_tokens,r.secondary_reset_at)+quotaEstimateCell(r)+'</div>'}
function quotaSummaryText(r){const parts=[];if(quotaWindowHasData(r,'primary'))parts.push((quotaWindowLabel(r,'primary')||'窗口 1')+' '+pct(r.primary_used_percent));else if(quotaWindowPresence(r,'primary')==='absent')parts.push('窗口 1 无');if(quotaWindowHasData(r,'secondary'))parts.push((quotaWindowLabel(r,'secondary')||'窗口 2')+' '+pct(r.secondary_used_percent));else if(quotaWindowPresence(r,'secondary')==='absent')parts.push('窗口 2 无');return parts.length?parts.join(' · '):'暂无额度快照'}
function tokenCostStack(r,total){const cost=r.cost_available||Number(r.cost_usd||0)>0?money(r.cost_usd):'缺价格'; const cls=r.cost_available?'cost-line':'cost-weak'; return '<span class="metric-stack"><b>'+compact(r.total_tokens)+'</b><span class="'+cls+'">'+esc(cost)+' · '+pct(ratio(r.total_tokens,total))+'</span></span>'}
function renderProviders(rows,total){
  document.getElementById('providers').innerHTML=rows.map(r=>'<tr>'+
    td('<a href="#history" data-route="'+providerID(r.provider)+'" data-history="'+esc(r.provider)+'">'+esc(r.provider||'unknown')+'</a>')+td(fmt(r.requests),'num')+td(pct(successRate(r)),'num')+
    td(perfCell(r),'num')+td(meterCell(compact(r.total_tokens),ratio(r.total_tokens,total),'var(--blue)'),'num')+td(costCell(r),'num')+td(compact(r.input_tokens),'num')+td(compact(r.output_tokens),'num')+
    td(compact(cacheTokens(r)),'num')+td(pct(cacheRate(r)),'num')+td(fmt(r.accounts||0),'num')+td(fmt(r.models||0),'num')+
    td(fmt(r.rate_limited||0),'num')+td(esc(r.last_seen||'-'))+'</tr>').join('') || '<tr><td colspan="14" class="muted">暂无 Provider 数据</td></tr>';
}
function renderKeySummaries(rows){
  const target=document.getElementById('key-summaries');
  if(!target)return;
  target.innerHTML=rows.map(r=>{
    const ok=(r.requests||0)-(r.failed||0);
    const providers=firstText(r.provider_names,r.provider,'-');
    return '<tr>'+
      td('<span class="pill">'+esc(r.key_id||'-')+'</span>')+
      td('<span class="pill">'+esc(r.protocol||'-')+'</span>')+
      td('<span class="metric-stack"><b title="'+esc(providers)+'">'+esc(providers)+'</b><span>'+fmt(r.providers||0)+' 个接入点</span></span>')+
      td(fmt(r.requests),'num')+
      td(pct(ratio(ok,r.requests)),'num')+
      td('<span class="metric-stack"><b>'+compact(r.total_tokens)+'</b><span>'+money(r.cost_usd)+'</span></span>','num')+
      td(fmt(r.models||0),'num')+
      td('<span class="'+((r.rate_limited||0)>0?'danger':'ok')+'">'+fmt(r.rate_limited||0)+'</span>','num')+
      td(esc(r.last_seen||'-'))+
    '</tr>';
  }).join('') || '<tr><td colspan="9" class="muted">暂无 Key 数据</td></tr>';
}
function costCell(r){return r.cost_available||Number(r.cost_usd||0)>0?'<span class="'+(r.cost_available?'ok':'muted')+'">'+money(r.cost_usd)+'</span>':'<span class="muted">缺价格</span>'}
function renderInsights(data){
  const accounts=[...(data.accounts||[])]; const t=data.totals||{}; const total=t.total_tokens||0; const bans=data.autobans||[];
  if(data.provider==='claude'){
    const top=accounts[0];
    const hottest=name=>accounts.filter(r=>claudeQuotaWindowOf(r,name)).sort((a,b)=>Number(claudeQuotaWindowOf(b,name).utilization||0)-Number(claudeQuotaWindowOf(a,name).utilization||0))[0];
    const used=(r,name)=>{const w=r&&claudeQuotaWindowOf(r,name);return w&&!w.reset_passed?Number(w.utilization||0):0};
    const line=(r,name)=>{const w=r&&claudeQuotaWindowOf(r,name);if(!w)return '暂无额度读数';const api=w.api||{};return pct(used(r,name))+(api.available?' · 余 '+money(api.remaining_usd)+'（API 价）':'')};
    const tone=(r,name)=>used(r,name)>=90?'tone-red':used(r,name)>=70?'tone-orange':'tone-green';
    const five=hottest('5h'), week=hottest('7d');
    const fittedFrom=[[week,'7d'],[five,'5h']].find(([r,name])=>{const f=r&&claudeQuotaWindowOf(r,name).fitted;return f&&f.available&&!f.cache_price_from});
    const fitted=fittedFrom?claudeQuotaWindowOf(fittedFrom[0],fittedFrom[1]).fitted:{};
    const fittedChange=fittedFrom&&claudeQuotaWindowOf(fittedFrom[0],fittedFrom[1]).change;
    const fittedBefore=fittedChange&&fittedChange.previous_cache_price_ratio!=null?' · 此前 '+(fittedChange.previous_cache_price_ratio*100).toFixed(0)+'%':'';
    const lowCache=[...accounts].filter(r=>(r.input_tokens||0)>0).sort((a,b)=>cacheRate(a)-cacheRate(b))[0];
    const noisy=[...accounts].sort((a,b)=>(b.rate_limited||0)-(a.rate_limited||0))[0];
    const items=[
      ['Token 集中度',top?accountName(top):'-',top?'Top 占 '+pct(ratio(top.total_tokens,total)):'暂无账号',ratio(top?.total_tokens||0,total)>50?'tone-orange':''],
      ['5 小时额度',five?accountName(five):'-',line(five,'5h'),tone(five,'5h')],
      ['7 天额度',week?accountName(week):'-',line(week,'7d'),tone(week,'7d')],
      ['实际缓存价',fitted.available?(fitted.cache_price_ratio*100).toFixed(0)+'% × API 价':'采样中',fitted.available?fittedFrom[1]+' 窗口 · ±'+(fitted.cache_price_ratio_se*100).toFixed(0)+'% · 回归 '+fmt(fitted.points)+' 个变化点'+fittedBefore:'需要至少 6 个额度变化点',''],
      ['缓存最低',lowCache?accountName(lowCache):'-',lowCache?'缓存率 '+pct(cacheRate(lowCache))+' · 输入 '+compact(lowCache.input_tokens):'暂无输入 Token',lowCache&&cacheRate(lowCache)<30?'tone-orange':'']
    ];
    if(noisy&&(noisy.rate_limited||0)>0)items.push(['429 最多',accountName(noisy),fmt(noisy.rate_limited)+' 次 · 失败 '+fmt(noisy.failed),'tone-red']);
    document.getElementById('insights').innerHTML=items.map(r=>'<div class="insight '+r[3]+'"><span>'+r[0]+'</span><b title="'+esc(r[1])+'">'+esc(r[1])+'</b><span>'+r[2]+'</span></div>').join('');
    return;
  }
  if(data.provider==='xai'){
    const top=accounts[0]; const unauthorized=accounts.find(r=>r.xai_state==='unauthorized'); const forbidden=accounts.find(r=>r.xai_state==='forbidden'); const exhausted=accounts.find(r=>r.xai_state==='free_usage_exhausted'); const limited=accounts.find(r=>r.xai_state==='rate_limited'); const noisy=[...accounts].sort((a,b)=>(b.rate_limited||0)-(a.rate_limited||0))[0];const tierCounts={free:0,super:0,heavy:0};accounts.forEach(r=>{const tier=String(r.xai_tier||'free').toLowerCase();tierCounts[tier]=(tierCounts[tier]||0)+1});
    const items=[
      ['Token 集中度',top?accountName(top):'-',top?'Top 占 '+pct(ratio(top.total_tokens,total)):'暂无账号',ratio(top?.total_tokens||0,total)>50?'tone-orange':''],
		['套餐分布','Free '+fmt(tierCounts.free)+' · Super '+fmt(tierCounts.super)+' · Heavy '+fmt(tierCounts.heavy),'认证元数据识别',''],
      ['401 失效',unauthorized?accountName(unauthorized):'0 个账号',unauthorized?'更换或重新登录 xAI 认证文件后解除':'当前没有认证失效','tone-'+(unauthorized?'red':'green')],
      ['403 拒绝',forbidden?accountName(forbidden):'0 个账号',forbidden?'xAI 权限拒绝，需检查账号权限或认证':'当前没有权限拒绝','tone-'+(forbidden?'red':'green')],
      ['免费额度',exhausted?accountName(exhausted):'正常',exhausted?'subscription:free-usage-exhausted，按 24 小时恢复':'当前没有免费额度耗尽',exhausted?'tone-red':'tone-green'],
      ['短期限流',limited?accountName(limited):'0 个账号',limited?'普通 429，仅短期退避后恢复':'当前没有短期限流',limited?'tone-orange':'tone-green'],
      ['缓存最低',accounts.length?accountName([...accounts].sort((a,b)=>cacheRate(a)-cacheRate(b))[0]):'-',accounts.length?'缓存率 '+pct(cacheRate([...accounts].sort((a,b)=>cacheRate(a)-cacheRate(b))[0])):'暂无输入 Token','']
    ];
    if(noisy&&(noisy.rate_limited||0)>0)items.push(['429 最多',accountName(noisy),fmt(noisy.rate_limited)+' 次 · 失败 '+fmt(noisy.failed),'tone-red']);
    document.getElementById('insights').innerHTML=items.map(r=>'<div class="insight '+r[3]+'"><span>'+r[0]+'</span><b title="'+esc(r[1])+'">'+esc(r[1])+'</b><span>'+r[2]+'</span></div>').join('');
    return;
  }
  const forbiddenRows=(data.forbidden_auths||[]).map(row=>Object.assign({},accounts.find(account=>sameStableAuthIdentity(row,account))||{},row));
  const top=accounts[0]; const quota=[...accounts].sort((a,b)=>maxQuota(b)-maxQuota(a))[0]; const lowCache=[...accounts].filter(r=>(r.input_tokens||0)>0).sort((a,b)=>cacheRate(a)-cacheRate(b))[0]; const noisy=[...accounts].sort((a,b)=>(b.rate_limited||0)-(a.rate_limited||0))[0]; const external=[...accounts].filter(r=>r.external_use_suspected).sort((a,b)=>(b.external_use_delta_percent||0)-(a.external_use_delta_percent||0))[0]; const invalid=[...accounts].filter(r=>r.invalid_auth&&is401InvalidAuthRow(r))[0]; const forbidden=forbiddenRows[0]||[...accounts].filter(r=>r.invalid_auth&&Number(r.invalid_auth_status_code)===403)[0]; const workspace=[...accounts].filter(r=>r.workspace_deactivated)[0];
  const qt=data.quota_trigger||{}; const triggerLine=qt.enabled?('最近 '+fmt(qt.last_success||0)+' 成功 / '+fmt(qt.last_failed||0)+' 失败 / '+fmt(qt.last_skipped||0)+' 跳过'):'默认关闭';
  const items=[
    ['Token 集中度',top?accountName(top):'-',top?'Top 占 '+pct(ratio(top.total_tokens,total)):'暂无账号',ratio(top?.total_tokens||0,total)>50?'tone-orange':''],
    ['额度触发',qt.enabled?((qt.mode||'probe')+' · '+(qt.interval_minutes||10)+'m'):'已关闭',triggerLine,qt.last_failed?'tone-orange':qt.enabled?'tone-green':''],
    ['自动禁用',fmt(bans.length)+' 个账号',bans.length?'429 等待 reset_at，401/402 需处理认证文件':'当前没有自动禁用',bans.length?'tone-red':'tone-green'],
    ['401 失效',invalid?accountName(invalid):'0 个账号',invalid?'已停止使用，替换或删除 json 后解除':'当前没有失效 json',invalid?'tone-red':'tone-green'],
    ['403 拒绝',forbidden?accountName(forbidden):'0 个账号',forbidden?'权限被拒绝，需检查账号权限或认证':'当前没有权限拒绝',forbidden?'tone-red':'tone-green'],
    ['402 工作区',workspace?accountName(workspace):'0 个账号',workspace?'Team 工作区失效，删除或替换 json 后解除':'当前没有工作区失效',workspace?'tone-orange':'tone-green'],
    ['外部消耗',external?accountName(external):'0 个账号',external?external.external_use_window+' +'+pct(external.external_use_delta_percent)+' · 本地 '+compact(external.external_use_local_tokens)+' tok':'未发现一号多卖迹象',external?'tone-red':'tone-green'],
    ['额度最高',quota?accountName(quota):'-',quota?quotaSummaryText(quota):'暂无额度快照',maxQuota(quota||{})>=90?'tone-red':maxQuota(quota||{})>=70?'tone-orange':''],
    ['缓存最低',lowCache?accountName(lowCache):'-',lowCache?'缓存率 '+pct(cacheRate(lowCache))+' · 输入 '+compact(lowCache.input_tokens):'暂无输入 Token',lowCache&&cacheRate(lowCache)<30?'tone-orange':'']
  ];
  if(noisy&&(noisy.rate_limited||0)>0){items.push(['429 最多',accountName(noisy),fmt(noisy.rate_limited)+' 次 · 失败 '+fmt(noisy.failed),'tone-red'])}
  document.getElementById('insights').innerHTML=items.map(r=>'<div class="insight '+r[3]+'"><span>'+r[0]+'</span><b title="'+esc(r[1])+'">'+esc(r[1])+'</b><span>'+r[2]+'</span></div>').join('');
}
function meterCell(value,width,color){width=Math.max(0,Math.min(100,Number(width||0)));return '<div class="cell-meter"><b>'+esc(value)+'</b><div class="bar"><span style="--color:'+color+';width:'+width.toFixed(1)+'%"></span></div></div>'}
function quotaText(percent,tokens){const p=pct(percent); const tok=Number(tokens||0)>0?compact(tokens)+' tok':'无窗口 Token'; return p+' · '+tok}
function quotaCompact(label,value,tokens,resetAt){const width=value==null?0:Math.min(100,Number(value));const title=quotaText(value,tokens);return '<div class="quota-compact" title="'+esc(resetText(resetAt))+'"><span>'+label+'</span><div class="bar"><span style="--color:'+colorForPct(width)+';width:'+width.toFixed(1)+'%"></span></div><b class="'+health(width)+'">'+esc(title)+'</b></div>'}
function sortAutobansByRemaining(rows){
  return [...(rows||[])].sort((a,b)=>autobanRemainingSortValue(a)-autobanRemainingSortValue(b)||Number(a.reset_at||0)-Number(b.reset_at||0));
}
function autobanRemainingSortValue(r){
  const seconds=Number(r&&r.seconds_remaining);
  return Number.isFinite(seconds)?Math.max(0,seconds):Number.MAX_SAFE_INTEGER;
}
function renderAutobans(rows){
  rows=sortAutobansByRemaining(rows);
  const pages=Math.max(1,Math.ceil(rows.length/autobanPageSize));
  autobanPage=Math.max(1,Math.min(autobanPage,pages));
  const start=(autobanPage-1)*autobanPageSize;
  const pageRows=rows.slice(start,start+autobanPageSize);
  document.getElementById('autoban-scope').textContent='显示 '+(rows.length?start+1:0)+'-'+Math.min(start+pageRows.length,rows.length)+' / '+rows.length+(isXAIPool()?' 个 xAI 异常账号':' 个自动禁用账号');
  document.getElementById('autoban-page-label').textContent=autobanPage+' / '+pages;
  document.getElementById('autoban-prev').disabled=autobanPage<=1;
  document.getElementById('autoban-next').disabled=autobanPage>=pages;
  const heads=document.getElementById('autobans').closest('table').querySelectorAll('thead th'); if(heads[4])heads[4].textContent=isXAIPool()?'检测时间':'封禁时间'; if(heads[5])heads[5].textContent=isXAIPool()?'恢复时间':'解禁时间'; if(heads[7])heads[7].textContent=isXAIPool()?'HTTP':'窗口 1'; if(heads[8])heads[8].textContent=isXAIPool()?'类型':'窗口 2';
  document.getElementById('autobans').innerHTML=pageRows.map(r=>'<tr>'+
    td(esc(r.source||r.auth_id||'-'))+td(esc(r.auth_index||'-'))+td(esc(r.window||'-'))+td(esc(r.reason||'-'))+
    td(esc(r.banned_at_text||'-'))+td(esc(isXAIPool()?r.reset_at_text:autobanResetText(r)))+td(esc(isXAIPool()?(Number(r.seconds_remaining)>=0?duration(r.seconds_remaining):'需处理'):autobanRemainingText(r)),'num')+
    td(isXAIPool()?fmt(r.last_status_code||0):pct(r.primary_used_percent),'num')+td(isXAIPool()?esc(xaiStateLabel(r.state)):pct(r.secondary_used_percent),'num')+'</tr>').join('') || '<tr><td colspan="9" class="muted">'+(isXAIPool()?'当前没有 xAI 异常账号':'当前没有被自动禁用的 Codex 账号')+'</td></tr>';
}
function costNote(r){return [r.legacy_usd?tr('旧版估算')+' '+money(r.legacy_usd):'',r.pending_requests?fmt(r.pending_requests)+' '+tr('笔待计价'):tr('已计价')].filter(Boolean).join(' · ')}
function modelPriceCell(r){
 const rate=r.base_rates,status=billLabel(r.price_status||'pending');
 const text=rate && rate.media?tr('分项计价'):rate && r.price_status!=='free'?tr('输入')+' $'+rate.input+' · '+tr('输出')+' $'+rate.output+(rate.schedule?' · '+tr('峰时'):''):status;
 return '<button type="button" class="rate-link" data-endpoint="'+esc(r.price_endpoint||r.provider)+'" data-model="'+esc(r.model)+'" data-status="'+esc(status)+'" data-focus="'+esc(JSON.stringify([activePage,r.price_endpoint||r.provider,r.model,r.alias]))+'">'+esc(text)+'</button>';
}
function renderModels(target,rows){
 replaceMarkup(target,rows.map(r=>{
 const alias=r.alias&&r.alias!==r.model?'<small>'+esc(r.alias)+'</small>':'';
 const note=r.pending_requests?fmt(r.pending_requests)+' '+tr('笔待计价'):r.legacy_usd?tr('含旧版估算'):'';
 return '<tr>'+td('<span class="model-name"><b>'+esc(r.model)+'</b>'+alias+'</span>')+td(esc(r.provider))+td(fmt(r.requests),'num')+td(compact(r.total_tokens),'num')+td('<span class="model-name">'+(r.pending_requests===r.requests?'—':money(r.cost_usd))+'<small>'+esc(note)+'</small></span>','num')+td(modelPriceCell(r))+td(perfCell(r),'num')+td(compact(r.input_tokens),'num')+td(compact(r.output_tokens),'num')+td(compact(cacheTokens(r)),'num')+td(pct(cacheRate(r)),'num')+'</tr>'
 }).join('')||'<tr><td colspan="11" class="muted">'+esc(tr('暂无模型数据'))+'</td></tr>');
}
function recentSessionCredentials(rows){
  const groups=new Map();
  for(const row of rows){
    const info=row.execution;
    if(!info?.session_ref||!info.credential_ref)continue;
    if(!groups.has(info.session_ref))groups.set(info.session_ref,new Set());
    groups.get(info.session_ref).add(info.credential_ref);
  }
  return groups;
}
function renderRecent(target,rows,mode){
  const sessions=mode==='codex'?recentSessionCredentials(rows):new Map();
  document.getElementById(target).innerHTML=rows.map(r=>{
    const who=mode==='provider'?firstText(r.provider,r.source,r.auth_index,'unknown'):firstText(r.auth_index,r.source,'unknown');
    const model=firstText(r.model,r.alias,'-');
    const cache=cacheTokens(r),cacheWrite=cacheWriteTokens(r);
    const price=r.cost_available||Number(r.cost_usd||0)>0?'<span class="cost-pill">'+money(r.cost_usd)+'</span>':'<span class="cost-weak">'+esc(billLabel(r.billing_status||'pending'))+'</span>';
    const statusClass=r.failed?'danger':((Number(r.status_code||200)>=400)?'warn':'ok');
    const detail=[tierText(r.service_tier),[billLabel(r.billing_status||'legacy'),r.price_detail].filter(Boolean).join(' · ')].filter(Boolean).join(' · ');
    const info=r.execution||{};
    const identity=[['客户端别名',info.alias],['路由模型',info.routed_model],['响应模型',info.response_model],['请求档位',info.requested_tier],['出站档位',info.outbound_tier],['响应档位',info.response_tier]].filter(pair=>pair[1]);
    const measures=(info.measurements||[]).map(m=>[m.name,m.value==null?'—':String(m.value)+' '+(m.unit||'')]);
    if(info.session_ref)identity.push(['宿主会话',info.session_ref]);
    if(info.upstream_code)identity.push(['上游错误码',info.upstream_code]);
    const crossed=sessions.get(info.session_ref)?.size>1;
    const notice=crossed?'<span class="status-pill warn">'+esc(tr('本页同一会话使用多个凭据'))+'</span>':'';
    const lines=identity.concat(measures);
    const more=lines.length?'<details><summary>'+esc(tr('执行明细'))+'</summary>'+lines.map(([k,v])=>'<div>'+esc(tr(k))+' · '+esc(v)+'</div>').join('')+'</details>':'';
    const reasoning=r.reasoning_effort?('推理 '+r.reasoning_effort+' · '):'';
    return '<tr>'+
      td('<div class="recent-model"><div class="recent-primary"><span class="model-chip" title="'+esc(firstText(r.model,model))+'">'+esc(model)+'</span></div><span class="recent-sub" title="'+esc(who+' · '+(r.time||'-'))+'">'+esc(who)+' · '+esc(r.time||'-')+'</span></div>','recent-model')+
      td('<div class="recent-badges"><span class="latency-pill '+latencyTone(r.latency_ms)+'">'+fmtLatencyMs(r.latency_ms)+'</span><span class="latency-pill '+latencyTone(r.ttft_ms)+'">'+fmtLatencyMs(r.ttft_ms)+'</span></div><span class="token-sub">流 · '+esc(throughput(r))+'</span>')+
      td('<span class="token-main">'+fmt(r.input_tokens)+' / '+fmt(r.output_tokens)+'</span><span class="token-sub">缓存 ↓ '+compact(cache)+(cacheWrite?(' · 写入 ↑ '+compact(cacheWrite)):'')+(r.reasoning_tokens?(' · 推理 '+compact(r.reasoning_tokens)):'')+'</span>','num')+
      td(price,'num')+
      td('<span class="detail-main">'+esc(detail)+'</span><span class="detail-sub">'+reasoning+'<span class="status-pill '+statusClass+'">'+esc(requestStatusText(r))+'</span></span>'+notice+more)+
    '</tr>';
  }).join('') || '<tr><td colspan="5" class="muted">暂无请求记录</td></tr>';
}
applyLocale();
load();

`
