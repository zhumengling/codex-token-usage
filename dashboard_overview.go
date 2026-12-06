package main

const dashboardOverview = `
let homeData=null, fileData=null, fileFilter='', homeFocus='', homeScroll=0, homeWindow='24h';
let historicalDetail=false, scrollToFailures=false;
const fileStates={available:'可用',expired:'已过期',disabled:'已停用',unavailable:'不可用',waiting:'等待加载',unknown:'状态未知'};
function poolLabel(name){return ({codex:'Codex',xai:'xAI',gemini:'Gemini',anthropic:'Claude',claude:'Claude',antigravity:'Antigravity',kimi:'Kimi','kimi-ai':'Kimi.ai',vertex:'Vertex',meta:'Muse (Meta)','gemini-interactions':'Interactions API'})[name]||name}
function filePage(name){return 'files-'+providerID(name).slice(9)}
function poolTarget(name){return name==='codex'||name==='xai'?name:name==='anthropic'?'claude':filePage(name)}
function homeEndpoint(){return (homeData?.endpoints||[]).find(p=>providerID(p.name)===activePage)}
function homePool(){return (homeData?.pools||[]).find(p=>filePage(p.name)===activePage)}
function endpointName(){return historicalDetail?(lastData?.providers||[]).find(p=>providerID(p.provider)===activePage)?.provider:homeEndpoint()?.name}
function replaceMarkup(id,html){
  const el=document.getElementById(id);
  if(el._markup===html)return;
  const anchor=el.contains(document.activeElement)?document.activeElement.dataset.focus:null;
  el.innerHTML=html;el._markup=html;
  if(anchor)findFocus(anchor)?.focus({preventScroll:true});
}
function findFocus(key){return [...document.querySelectorAll('[data-focus]')].find(el=>el.dataset.focus===key)}
function routeLink(page,label,classes,filter='',provider=''){
  const key=page+'|'+filter;
  return '<a href="#'+encodeURIComponent(key)+'" class="'+classes+'" data-route="'+esc(page)+'" data-filter="'+esc(filter)+'" data-focus="'+esc(key)+'" data-provider="'+esc(provider)+'">'+esc(label)+'</a>';
}
function moduleCard(title,page,value,unit,foot){
  return '<article class="module-card"><div class="module-heading">'+routeLink(page,title,'module-link')+'<span class="module-arrow" aria-hidden="true">↗</span></div><div class="module-value"><strong>'+esc(value)+'</strong><span>'+esc(unit)+'</span></div><div class="module-foot">'+foot+'</div></article>';
}
const familyNames={OpenAI:'OpenAI 兼容',Meta:'Muse (Meta)','Gemini Interactions':'Interactions API'};
const familyOrder=['Kimi','Gemini','Interactions API','Codex','Muse (Meta)','xAI','Claude','Vertex','Antigravity','OpenAI 兼容'];
function moduleGroup(label,items,familyOf,cardFor){
  if(!items.length)return '';
  const rows=new Map();
  for(const item of items){
    const family=familyOf(item);
    if(!rows.has(family))rows.set(family,[]);
    rows.get(family).push(cardFor(item));
  }
  const rank=name=>familyOrder.includes(name)?familyOrder.indexOf(name):familyOrder.length;
  const families=[...rows.keys()].sort((a,b)=>rank(a)-rank(b)||a.localeCompare(b));
  const contents=families.map(family=>'<section class="module-family" data-family="'+esc(family)+'"><h3><span class="module-mark" aria-hidden="true"></span>'+esc(tr(family))+'</h3><div class="module-grid">'+rows.get(family).join('')+'</div></section>').join('');
  return '<section class="home-section"><h2>'+esc(tr(label))+' <small>'+items.length+'</small></h2>'+contents+'</section>';
}
function poolTitle(name){return poolLabel(name)+' '+tr('账号池')}
function renderHome(){
  if(!homeData)return;
  const {pools,endpoints,config_status,file_status,host_ok,ingestion,recovery}=homeData;
  function nav(page,title,name){
    return '<button class="tab" role="tab" data-target="'+esc(page)+'"'+(name?' data-provider="'+esc(name)+'"':'')+'>'+esc(title)+'</button>';
  }
  const navGroup=(label,buttons)=>buttons.length?'<span class="rail-label">'+esc(tr(label))+'</span>'+buttons.join(''):'';
  replaceMarkup('module-nav',navGroup('账号反代',pools.map(p=>nav(poolTarget(p.name),poolTitle(p.name))))+navGroup('AI 提供商',endpoints.map(p=>nav(providerID(p.name),p.name,p.name))));
  replaceMarkup('home-pools',moduleGroup('账号反代',pools,p=>p.name==='kimi-ai'?'Kimi':poolLabel(p.name),p=>{
    const states=p.states;
    const notes=Object.entries(fileStates).filter(([key])=>key!=='available'&&states[key]).map(([key,label])=>routeLink(filePage(p.name),fmt(states[key])+' '+tr(label),'module-state issue',key));
    const value=(states.unknown?'—':fmt(states.available||0))+' / '+fmt(p.total);
    return moduleCard(poolTitle(p.name),poolTarget(p.name),value,tr('账号可用'),notes.join('')||esc(tr('全部可用')));
  }));
  replaceMarkup('home-endpoints',moduleGroup('AI 提供商',endpoints,p=>familyNames[p.family]||p.family,p=>{
    const id=providerID(p.name);
    const failure=p.failed?routeLink(id,fmt(p.failed)+' '+tr('次失败'),'module-state issue','failed'):esc(tr(p.requests?'无失败请求':'本期暂无请求'));
    const stamp=p.last?'<time>'+esc(tr('最近请求'))+' '+esc(new Date(p.last*1000).toLocaleString(currentLang==='en'?'en-GB':'zh-CN',{month:'numeric',day:'numeric',hour:'2-digit',minute:'2-digit'}))+'</time>':'';
    return moduleCard(p.label||p.name,id,fmt(p.requests),tr('次请求'),(p.disabled?esc(tr('已停用'))+' · ':'')+failure+stamp);
  }));
  const notices=[];
  if(config_status!=='ok')notices.push(tr('接入点配置读取不完整')+' · '+config_status);
  if(file_status!=='ok')notices.push(tr('账号文件清单读取不完整')+' · '+file_status);
  if(!host_ok)notices.push(tr('无法读取宿主状态，账号可用数待确认'));
  if(ingestion?.write_failures)notices.push(tr('用量写入失败')+' × '+fmt(ingestion.write_failures));
  if(ingestion?.state_update_failures)notices.push(tr('账号状态更新失败')+' × '+fmt(ingestion.state_update_failures));
  if(recovery)notices.push(tr('数据库恢复后，较早的用量和预算可能不完整')+' · '+recovery.changed_at+' · '+recovery.result);
  document.getElementById('home-notice').hidden=!notices.length;
  document.getElementById('notice-label').textContent=tr('系统提示')+' · '+notices.length;
  replaceMarkup('notice-body',notices.map(n=>'<p>'+esc(n)+'</p>').join(''));
  const empty=document.getElementById('home-empty');
  empty.hidden=!!(pools.length||endpoints.length||config_status!=='ok'||file_status!=='ok');
  empty.textContent=tr('尚未发现账号文件或 AI 接入点。可在 CPA 的认证文件或 AI 提供商页面添加。');
}
function renderFileTable(){
  const rows=(fileData?.files||[]).filter(f=>!fileFilter||f.state===fileFilter);
  document.getElementById('pool-heading').textContent=fileFilter?tr(fileStates[fileFilter]):tr('账号文件');
  replaceMarkup('pool-cols','<tr>'+['账号','文件','状态','请求数'].map(v=>'<th>'+esc(tr(v))+'</th>').join('')+'</tr>');
  replaceMarkup('pool-files',rows.map(f=>'<tr><td>'+esc(f.label)+'</td><td>'+esc(f.file)+'</td><td>'+esc(tr(fileStates[f.state]))+'</td><td>'+esc(f.requests==null?'—':fmt(f.requests))+'</td></tr>').join('')||'<tr><td colspan="4">'+esc(tr(fileData?'没有匹配的账号文件':'加载中...'))+'</td></tr>');
}
function navigate(page,filter='',record=true,historical=false){
  if(activePage==='overview'&&page!=='overview'){
    homeScroll=window.scrollY;homeFocus=document.activeElement?.dataset.focus||'';homeWindow=document.getElementById('window').value;
  }
  clearTimeout(summaryStaleRefreshTimer);
  summaryAbortController?.abort();activeProviderReport?.controller?.abort();activeProviderReport=null;
  if(ratePanel.open)ratePanel.close();
  historicalDetail=historical;fileFilter=filter;failedReportProvider='';scrollToFailures=filter==='failed';
  if(page==='overview')document.getElementById('window').value=homeWindow;
  lastData=null;fileData=null;activePage=page;
  if(filter==='failed')failedReportProvider=endpointName()||historical;
  if(record)history.pushState({usagePage:page,filter,historical},'');
  setNavigation(false);switchPage(page);
  if(page==='overview'){window.scrollTo(0,homeScroll);findFocus(homeFocus)?.focus({preventScroll:true})}
  else {window.scrollTo(0,0);document.getElementById('page-title').focus({preventScroll:true})}
  load(false,false,{abortPrevious:true});
}
function initOverview(){
  history.replaceState({usagePage:'overview'},'');
  window.addEventListener('popstate',event=>navigate(event.state?.usagePage||'overview',event.state?.filter||'',false,event.state?.historical||false));
  document.addEventListener('click',e=>{
    const link=e.target.closest('[data-route]');if(!link)return;
    e.preventDefault();navigate(link.dataset.route,link.dataset.filter||'',true,link.dataset.history||false);
  });
}
`
