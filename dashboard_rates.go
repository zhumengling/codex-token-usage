package main

const dashboardRates = `
const ratePanel=document.getElementById('rate-panel'),rateForm=document.getElementById('rate-form'),rateContent=document.getElementById('rate-content'),rateMessage=document.getElementById('rate-message');
let rateRequest,rateAnchor='',rateURL='';
function billLabel(s){return tr(({priced:'已匹配',free:'已确认免费',pending:'等待报价',missing_usage:'缺少计量数据',legacy:'旧版估算'})[s]||s)}
function rateDate(s){return s?new Date(s).toLocaleString(currentLang==='en'?'en-GB':'zh-CN'):'—'}
function priceFields(p){
 const items=[['输入',p.Prompt],['输出',p.Completion],['缓存读取',p.CacheReadSet?p.CacheRead:p.CacheSet?p.Cache:p.Prompt],['缓存写入',p.CacheCreateSet?p.CacheCreation:p.Prompt]];
 for(const [k,n] of Object.entries(p.Media||{}))items.push([({seconds:'每秒输出',characters:'每个输入字符',images:'每张图像',image_input:'图像输入',image_output:'图像输出',audio_input:'语音输入',audio_output:'语音输出',cached_image:'图像缓存',cached_audio:'语音缓存'})[k]||k,n]);
 return items.map(([key,v])=>'<div><dt>'+esc(tr(key))+'</dt><dd>$'+esc(String(v))+'</dd></div>').join('');
}
function showRates(data){
 const v=data.current,p=v?.Price;
 const field=(k,val)=>'<div><dt>'+esc(tr(k))+'</dt><dd>'+esc(val)+'</dd></div>';
 const catalog=data.catalog==='custom'?tr('自定义价格目录'):data.catalog;
 const source=p?.Source==='contract'?tr('合同价'):[catalog,p?.Source].filter(Boolean).join(' · ');
 const headers=(p?.Schedule?field('时段费率',tr('表中为峰时价，谷时按 50% 计价')):'')+field('报价来源',source)+field('生效时间',v?rateDate(v.Starts*1000):'—')+field('服务档位',(data.tiers||[]).join(' / ')||'—')+field('最近检查',rateDate(data.last_checked))+field('下次例行检查',data.auto_update?rateDate(data.next_check):tr('自动更新已关闭'));
 const versions=(data.history||[]).map(h=>'<li><time>'+esc(rateDate(h.Starts*1000))+'</time><strong>'+esc(h.Binding||h.Price.Source)+'</strong><span>'+esc(h.Binding?tr('等价模型'):tr('输入')+' $'+h.Price.Prompt+' · '+tr('输出')+' $'+h.Price.Completion)+'</span></li>').join('');
 rateContent.innerHTML='<h3>'+esc(tr('基础单价 · 美元 / 百万 Token'))+'</h3>'+(p?'<dl class="rate-amounts">'+priceFields(p)+'</dl>':'<p>'+esc(billLabel('pending'))+'</p>')+'<dl class="rate-meta">'+headers+'</dl><h3>'+esc(tr('历史费率'))+'</h3>'+(versions?'<ul>'+versions+'</ul>':'<p>'+esc(tr('暂无费率版本'))+'</p>');
 rateForm.hidden=!data.editable;
 if(p && data.tiers?.length){
 const detail=v=>v.PromptSet&&v.CompletionSet?'$'+v.Prompt+' / $'+v.Completion:'';
 const rates=[['priority',detail(p.Priority)],['flex',detail(p.Flex)]].filter(([,v])=>v);
 if(rates.length)rateContent.querySelector('.rate-meta').insertAdjacentHTML('beforeend',rates.map(([tier,v])=>field(tier+' · USD / M',v)).join(''));
 }
}
async function loadRates(options={}){
 rateRequest?.abort();const controller=new AbortController();rateRequest=controller;
 try{
 const key=managementKey();const res=await fetch(rateURL,{...options,signal:controller.signal,headers:{Authorization:'Bearer '+key,Accept:'application/json','Content-Type':'application/json'}});
 if(res.status===401)rejectManagementKey(key);
 const data=await res.json();if(!res.ok)throw Error(data.error||'HTTP '+res.status);
 if(rateRequest!==controller||!ratePanel.open)return;
 showRates(data);rateMessage.textContent=options.method?tr('费率已保存'):ratePanel.dataset.status;
 if(options.method){rateForm.reset();rateForm.elements.kind.onchange();load(false,true,{abortPrevious:true});if(activeProviderReport)loadActiveProviderReport(true)}
 }catch(e){if(!controller.signal.aborted)rateMessage.textContent=tr('读取或保存费率失败')+' · '+e.message}
}
document.addEventListener('click',e=>{
 const el=e.target.closest('.rate-link');if(!el)return;
 rateAnchor=el.dataset.focus;ratePanel.dataset.status=el.dataset.status;
 rateURL=providerReportApi.replace('/provider-report','/model-price')+'?'+new URLSearchParams({endpoint:el.dataset.endpoint,model:el.dataset.model});
 document.getElementById('rate-heading').textContent=el.dataset.model;
 document.getElementById('rate-endpoint').textContent=el.dataset.endpoint.replace(/^pool:/,'');
 rateContent.replaceChildren();rateMessage.textContent=tr('加载中...');rateForm.reset();rateForm.elements.kind.onchange();rateForm.hidden=true;rateForm.elements.effective.value=new Date().toISOString().slice(0,10);
 ratePanel.showModal();document.getElementById('rate-close').focus();loadRates();
});
document.getElementById('rate-close').onclick=()=>ratePanel.close();
ratePanel.addEventListener('close',()=>{rateRequest?.abort();findFocus(rateAnchor)?.focus({preventScroll:true})});
rateForm.elements.kind.onchange=()=>{
 const bind=rateForm.elements.kind.value==='binding';
 rateForm.querySelector('.rate-fields').hidden=bind;rateForm.querySelector('.rate-binding').hidden=!bind;
 for(const key of ['input','output','cache'])rateForm.elements[key].disabled=bind;
 rateForm.elements.binding.disabled=!bind;
};
rateForm.onsubmit=async e=>{
 e.preventDefault();
 const f=rateForm.elements,submit=rateForm.querySelector('[type=submit]');if(submit.disabled)return;
 const body={effective_from:f.effective.value};
 if(f.kind.value==='binding')body.binding=f.binding.value.trim();else{body.input=+f.input.value;body.output=+f.output.value;if(f.cache.value!=='')body.cache_read=+f.cache.value}
 submit.disabled=true;try{await loadRates({method:'POST',body:JSON.stringify(body)})}finally{submit.disabled=false}
};
`
