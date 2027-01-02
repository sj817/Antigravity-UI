function agUi(){
  if(!window.electronNative || document.getElementById('agu-style')) return
  const $=s=>document.querySelector(s)
  const test=id=>$('[data-testid="'+id+'"]')
  const make=(tag,cls,text)=>{
    const el=document.createElement(tag)
    el.className=cls
    if(text!=null)el.textContent=text
    return el
  }
  const css=make('style','',`
    .agu-settings-patch{flex:none;margin:6px 12px 10px;padding:10px 4px 0;border-top:1px solid color-mix(in srgb,currentColor 12%,transparent);font:12px/18px "Segoe UI",sans-serif}
    .agu-settings-patch span{opacity:.65}
    #agu-guard,#agu-remove{display:flex;align-items:center;gap:8px;width:100%;color:inherit;background:transparent;padding:7px 8px;margin:4px -8px;border:0;border-radius:8px;cursor:pointer;font:13px/18px "Segoe UI",sans-serif}
    #agu-guard:hover,#agu-guard:focus-visible{background:color-mix(in srgb,currentColor 8%,transparent)}
    #agu-guard b{margin-left:auto;font-weight:500;font-size:12px;opacity:.76}
    #agu-remove:hover,#agu-remove:focus-visible{color:#d04738;background:#d0473812}
    .agu-btn,.agu-item,.agu-row,.agu-head{font:inherit;color:inherit;display:flex;align-items:center;gap:8px;text-align:left;cursor:pointer;border:0;background:transparent;border-radius:7px}
    .agu-btn{flex:none;justify-content:center;width:26px;height:26px;border-radius:50%;-webkit-app-region:no-drag}
    .agu-btn:hover,.agu-btn[aria-pressed=true],.agu-row:hover,.agu-head:hover,.agu-item:hover,.agu-item:focus-visible,.agu-row[aria-current=true]{background:color-mix(in srgb,currentColor 9%,transparent)}
    .agu-popup,.agu-tip{position:fixed;z-index:2147483646;font:13px/1.5 "Segoe UI","Microsoft YaHei",sans-serif;border-radius:12px;box-shadow:0 5px 24px #0002}
    .agu-popup{padding:5px;background:Canvas;color:CanvasText;border:1px solid #8884;min-width:184px}
    .agu-item{padding:6px 10px;width:100%}.agu-item:last-child{border-top:1px solid #8883;margin-top:4px}
    .agu-item:disabled{opacity:.45;cursor:default}
    .agu-tip{white-space:pre-line;max-width:min(390px,95vw);max-height:80vh;overflow:auto;background:#1c1c1f;color:white;padding:6px 11px;font-size:12px;pointer-events:none}
    .agu-list{overflow:auto;height:100%;width:100%;padding:0 8px 10px;scrollbar-width:thin;font-size:14px}
    .agu-row,.agu-head{width:100%;padding:6px 8px;min-height:32px;text-decoration:none}
    .agu-head{font-size:12px;opacity:.7;margin-top:9px}
    .agu-row span{white-space:nowrap;overflow:hidden;text-overflow:ellipsis;flex:1}
    .agu-row small,.agu-head small{font-size:11px;opacity:.68;margin-left:auto;white-space:nowrap}
    .agu-row i{width:7px;height:7px;border-radius:50%;background:#4193ec;flex:none}
    .agu-row i.run{background:#18b390}.agu-row i.wait{background:#db972e}

    .agu-hide{position:absolute!important;inset:0;visibility:hidden!important;pointer-events:none!important}
    .agu-head{gap:5px;font:12px/18px "Segoe UI","Microsoft YaHei",sans-serif;padding:5px 8px;min-height:28px;opacity:.66}
    .agu-head svg{width:14px;height:14px;flex:none;transition:transform .12s}
    .agu-head[aria-expanded=true] svg{transform:rotate(90deg)}
    .agu-native:empty,.agu-native:not(:empty)+.agu-row{display:none!important}
    .agu-native{width:100%;min-width:0;min-height:32px}
    .agu-list{box-sizing:border-box;position:relative;line-height:20px}
    .agu-btn{padding:0;color:inherit;display:inline-flex;align-items:center}
    .agu-btn svg{display:block;flex-shrink:0}
    .agu-quota{
      --agu-hover:#f1f2f3;--agu-rule:#edeeee;--agu-muted:#8e8f90;
      position:fixed;z-index:2147483645;box-sizing:border-box;width:min(262px,calc(100vw - 12px));max-height:calc(100vh - 14px);
      padding:6px;overflow:auto;scrollbar-width:thin;border:0;border-radius:16px;user-select:none;
      background:#fff;color:#1a1c1f;box-shadow:0 0 0 .5px #0000001a,0 8px 16px -4px #0000001f;
      font:400 13px/21px "Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;-webkit-app-region:no-drag
    }
    :is(.dark,[data-theme="dark"]) .agu-quota{--agu-hover:#414345;--agu-rule:#444649;--agu-muted:#a9aaad;color:#f4f4f4;background:#292a2c}
    .agu-quota section{margin:0;padding:0}
    .agu-quota header,.agu-line,.agu-foot button{
      box-sizing:border-box;display:flex;align-items:center;gap:8px;min-height:31px;padding:5px 8px;
      border:0;border-radius:12px;color:inherit;background:transparent;font:inherit;letter-spacing:normal
    }
    .agu-quota header{min-height:26px;padding-block:3px;line-height:20px;font-size:12px;color:var(--agu-muted)}
    .agu-rule{height:1px;margin:6px 8px;background:var(--agu-rule)}
    .agu-line{justify-content:space-between;cursor:default;outline:none}
    .agu-line span:last-child{font-variant-numeric:tabular-nums;white-space:nowrap}
    .agu-line[data-active],.agu-foot button:is(:hover,:focus-visible){background:var(--agu-hover);outline:none}
    .agu-foot{display:flex;align-items:center}
    .agu-foot button{cursor:pointer}
    .agu-foot button:first-child{flex:1}
    .agu-foot button:disabled{opacity:.5}
    .agu-foot:not(:hover):not(:focus-within) button:last-child{opacity:0}
    .agu-foot svg{width:14px;height:14px}
    .agu-reset{
      position:fixed;z-index:2147483647;pointer-events:none;box-sizing:border-box;max-width:calc(100vw - 12px);
      padding:5px 12px;border:1px solid transparent;border-radius:16px;background:#1a1c1f;color:white;
      box-shadow:0 8px 18px #0f172a33;letter-spacing:-.15px;
      font:430 13px/18px "Segoe UI","PingFang SC","Microsoft YaHei",sans-serif
    }
    @media(prefers-reduced-motion:no-preference){
      .agu-reset{animation:agu-tooltip-in .15s cubic-bezier(.16,1,.3,1)}
      @keyframes agu-tooltip-in{from{opacity:0;transform:scale(.97)}to{opacity:1;transform:scale(1)}}
    }

    [data-testid="settings-button"].agu-settings{width:calc(100% - 38px)!important;max-width:calc(100% - 38px)!important;margin-right:38px!important;min-width:0!important;box-sizing:border-box}
    .agu-btn.agu-quota-trigger{position:absolute;width:28px;height:28px;min-width:28px;min-height:28px;box-sizing:border-box;z-index:2;overflow:visible;background:transparent;--agu-track:#dfdfdf;--agu-fill:#686868;--agu-mark:#cdcdcd}
    :is(.dark,[data-theme="dark"]) .agu-quota-trigger{--agu-track:#484848;--agu-fill:#c2c2c2;--agu-mark:#929292}
    .agu-quota-trigger svg{width:24px!important;height:24px!important;overflow:visible;pointer-events:none}
    .agu-quota-trigger g{transform-box:view-box;transform-origin:center}
    .agu-quota-trigger .agu-arc{stroke:var(--agu-fill);transition:stroke-dashoffset .32s ease,opacity .16s}
    .agu-quota-trigger .agu-arc[data-low]{stroke:#d97706}
    .agu-quota-trigger[data-part="0"] g:first-child,.agu-quota-trigger[data-part="1"] g:nth-child(2){transform:scale(1.08)}
    .agu-quota-trigger[data-part="0"] g:nth-child(2) .agu-arc,.agu-quota-trigger[data-part="1"] g:first-child .agu-arc{opacity:.35}
    .agu-quota-trigger:focus-visible{outline:2px solid currentColor;outline-offset:2px}
    @media(prefers-reduced-motion:reduce){.agu-quota-trigger g{transform:none!important}.agu-quota-trigger .agu-arc{transition:none}}
    [data-testid="conversation-view"] .inline-pill[data-uri] .agu-empty-icon{display:none!important}

  `)
  css.id='agu-style'
  document.head.append(css)
  // Lucide 0.542.0 (except the two-period quota meter), see Lucide-LICENSE.txt
  const icons={
  "activity": "<path d=\"M3 6h18\"/><path d=\"M7 12h10\"/><path d=\"M10 18h4\"/>",
  "quota": '<path d="M15.25 11.15Q16 10.4 16.75 11.15L20.85 15.25Q21.6 16 20.85 16.75L16.75 20.85Q16 21.6 15.25 20.85L11.15 16.75Q10.4 16 11.15 15.25Z" fill="var(--agu-mark)" stroke="none"/>',
  "folder": "<path d=\"m6 14 1.5-2.9A2 2 0 0 1 9.24 10H20a2 2 0 0 1 1.94 2.5l-1.54 6a2 2 0 0 1-1.95 1.5H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h3.9a2 2 0 0 1 1.69.9l.81 1.2a2 2 0 0 0 1.67.9H18a2 2 0 0 1 2 2v2\"/>",
  "copy": "<rect width=\"14\" height=\"14\" x=\"8\" y=\"8\" rx=\"2\" ry=\"2\"/><path d=\"M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2\"/>",
  "relative": "<path d=\"m10 18 3-3-3-3\"/><path d=\"M14 2v4a2 2 0 0 0 2 2h4\"/><path d=\"M4 11V4a2 2 0 0 1 2-2h9l5 5v13a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-3a2 2 0 0 1 2-2h7\"/>",
  "arrow": "<path d=\"m9 18 6-6-6-6\"/>",
  "refresh": "<path d=\"M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8\"/><path d=\"M21 3v5h-5\"/><path d=\"M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16\"/><path d=\"M8 16H3v5\"/>"
}
  const svg=name=>'<svg aria-hidden="true" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8">'+icons[name]+'</svg>'
  function button(cls,icon,title){
    const el=make('button',cls)
    el.type='button'
    el.setAttribute('aria-label',title)
    el.innerHTML=svg(icon)
    if(icon==='quota'){
      el.firstChild.setAttribute('viewBox','2.5 2.5 27 27')
      el.firstChild.setAttribute('stroke-width','2')
    }
    return el
  }
  let store,router,cloud
  // The sidebar is virtualized. Read the same providers as the native rows.
  function providers(el){
    if(!el)return
    let node=el[Object.keys(el).find(k=>k.startsWith('__reactFiber$'))]
    for(;node;node=node.return){
      const v=node.memoizedProps?.value
      if(v?.store?.getState&&v.store.getState()?.trajectorySummaries)store=v.store
      if(v?.navigate&&v.buildLocation)router=v
      if(v?.core?.cloudCodeService)cloud=v.core.cloudCodeService
    }
  }
  const summaries=()=>store?.getState()?.trajectorySummaries?.summaries||{}
  const activeId=()=>location.pathname.match(/^\/c\/([^/]+)/)?.[1]||$('[data-selected=true][data-cascade-id]')?.dataset.cascadeId
  const scope='[data-testid="conversation-view"],[data-testid="side-question-panel"],[data-markdown-root], [data-markdown-scope]'
  function link(e){
    const a=e.target.closest?.('[data-uri],a[href],[data-file-uri]')
    if(!a||!a.closest(scope)||a.closest('[contenteditable=true]'))return
    return a.dataset.uri||a.getAttribute('href')||a.dataset.fileUri
  }
  const mac=/Mac/i.test(navigator.platform)
  const sep=mac?'/':'\\'
  const revealLabel=mac?'在访达中显示':'在文件资源管理器中显示'
  function localPath(raw){
    if(!raw)return
    if(typeof raw==='object'){
      if(raw.scheme!=='file'||raw.authority)return
      raw=raw.path
    }
    if(/^file:/i.test(raw)){
      const url=new URL(raw)
      if(url.hostname)return
      raw=decodeURIComponent(url.pathname)
    }else raw=raw.replace(/#L\d+.*$/i,'')
    if(mac){
      if(!raw.startsWith('/')||raw.startsWith('//')||raw.includes('\0'))return
      return raw.replace(/:\d+(?::\d+)?$/,'').replace(/\/+$/,'')||'/'
    }
    raw=raw.replace(/^\/([a-z]:)/i,'$1').replaceAll('/','\\').replace(/:\d+(?::\d+)?$/,'')
    if(!/^[a-z]:\\/i.test(raw)||/[\x00-\x1f<>:"|?*]/.test(raw.slice(2)))return
    return raw
  }
  function workspaces(id){
    const s=summaries()[id]
    let roots=s?.trajectoryMetadata?.workspaceUris
    if(!roots?.length)roots=s?.workspaces?.map(w=>w.workspaceFolderAbsoluteUri)||[]
    const paths=[...new Set(roots.map(localPath).filter(Boolean).map(x=>mac?x:x.replace(/\\+$/,'')))].sort((a,b)=>b.length-a.length)
    return paths
  }
  function relative(file,id){
    const paths=workspaces(id)
    const norm=p=>mac?p:p.toLowerCase()
    const key=norm(file)
    const root=paths.find(x=>key===norm(x)||key.startsWith(norm(x)+sep)||x==='/')
    if(root)return file.slice(root==='/'?1:root.length+1)||'.'
    if(paths.length===1&&(mac||key[0]===norm(paths[0])[0])){
      const a=paths[0].split(sep),b=file.split(sep)
      while(a.length&&b.length&&norm(a[0])===norm(b[0])){a.shift();b.shift()}
      return [...a.map(()=>'..'),...b].join(sep)||'.'
    }
  }
  const fiber=el=>el?.[Object.keys(el||{}).find(k=>k.startsWith('__reactFiber$'))]
  const nativeSelector='[data-testid="conversation-row-sidebar"][data-cascade-id]'
  function current(node){
    let top=node
    while(top?.return)top=top.return
    return top?.stateNode?.current===top?node:node?.alternate||node
  }
  function actions(id,e){
    let roots=[]
    try{roots=workspaces(id)}catch{}
    const wrap=fn=>async()=>{
      try{await fn()}catch{toast('操作失败',e.clientX,e.clientY)}
    }
    function forPath(path){
      const rel=relative(path,id)
      return [
        {id:'agu-path',label:'复制路径',onClick:wrap(()=>navigator.clipboard.writeText(path))},
        {id:'agu-relative',label:'复制相对路径',disabled:!rel,onClick:wrap(()=>rel&&navigator.clipboard.writeText(rel))},
        {id:'agu-reveal',label:'📂  '+revealLabel,onClick:wrap(()=>window.electronNative.revealInFilePicker(fileUrl(path)))}
      ]
    }
    if(!roots.length)return ['复制路径','复制相对路径','📂  '+revealLabel].map((label,i)=>({id:'agu-'+i,label,disabled:true}))
    if(roots.length===1)return forPath(!mac&&roots[0].length===2?roots[0]+'\\':roots[0])
    return roots.map((path,i)=>({id:'agu-root-'+i,type:'submenu',label:path,items:forPath(path)}))
  }
  function fileUrl(path){
    if(mac)return 'file://'+path.split('/').map(encodeURIComponent).join('/')
    return 'file:///'+path.split('\\').map((p,i)=>i?encodeURIComponent(p):p).join('/')
  }
  // Resolve the app's lazy menu before its bubble handler serializes the items.
  function extendMenu(row,id,e){
    for(let n=current(fiber(row));n;n=n.return){
      const resolve=n.memoizedProps?.items
      if(typeof resolve!=='function')continue
      const items=resolve()
      if(!Array.isArray(items))continue
      const copy=items.find(i=>i?.id==='copy')
      if(!copy?.items)continue
      const extra=actions(id,e)
      const keep=copy.items.filter(x=>!x.id?.startsWith('agu-'))
      copy.items=[...keep,{id:'agu-divider',type:'separator'},...extra]
      const open=extra.find(x=>x.id==='agu-reveal')
      if(open){
        const index=items.findIndex(x=>x.id==='agu-open')
        items.splice(index<0?items.indexOf(copy)+1:index,index<0?0:1,{...open,id:'agu-open'})
      }
      return true
    }
    return false
  }
  function handleConversation(row,e){
    const id=row.dataset.aguId||row.dataset.cascadeId
    if(!id)return false
    if(!row.dataset.aguId){
      try{extendMenu(row,id,e)}catch(error){console.warn('AG UI menu',error)}
      return true
    }
    stop(e)
    const original=test('conversation-list-sidebar')?.querySelector(nativeSelector+'[data-cascade-id="'+CSS.escape(id)+'"]')
    if(original){
      original.dispatchEvent(new MouseEvent('contextmenu',{bubbles:true,cancelable:true,button:2,clientX:e.clientX,clientY:e.clientY}))
      return true
    }
    const options=[{id:'agu-title',label:'复制对话名称',onClick:()=>navigator.clipboard.writeText(row.title)},
      {id:'agu-id',label:'复制对话 ID',onClick:()=>navigator.clipboard.writeText(id)},...actions(id,e)]
    const callbacks=new Map()
    function serialize(items,prefix=''){
      return items.map(({id,label,type,items,disabled,onClick})=>{
        id=prefix+id
        callbacks.set(id,onClick)
        return {id,label,type,disabled,submenu:items&&serialize(items,id+'/')}
      })
    }
    window.electronNative.showContextMenu(serialize(options)).then(key=>callbacks.get(key)?.())
    return true
  }

  // Reuse the original sidebar row under the same React providers. The native
  // virtualizer only mounts visible rows, so copying its DOM would lose handlers.
  let bridge
  function clearNativeRows(){
    if(!bridge)return
    const {host,render,wrapper}=bridge
    bridge=null
    if(host.render===wrapper){host.render=render;host.forceUpdate()}
  }
  function mountNativeRows(){
    const sample=test('conversation-list-sidebar')?.querySelector(nativeSelector)
    if(!sample&&!bridge)return
    if(!bridge){
      let n=current(fiber(sample))
      while(n&&!(n.memoizedProps?.cascadeId===sample.dataset.cascadeId&&n.elementType?.$$typeof===Symbol.for('react.memo')))n=n.return
      if(!n)return
      const Row=n.elementType,contexts=[]
      let symbol
      for(n=n.return;n;n=n.return){
        const children=n.memoizedProps?.children
        const child=Array.isArray(children)?children.find(c=>c?.$$typeof):children
        if(child?.$$typeof)symbol=child.$$typeof
        if(n.tag===10)contexts.push(n)
        if(n.tag===1&&n.stateNode?.forceUpdate&&n.stateNode?.render&&n.type?.getDerivedStateFromError)break
      }
      if(!n||![Symbol.for('react.element'),Symbol.for('react.transitional.element')].includes(symbol))return
      const host=n.stateNode,render=host.render
      const element=(type,props,key=null)=>({$$typeof:symbol,type,key,ref:null,props,_owner:null})
      const Component=Object.getPrototypeOf(n.type)
      if(!Component?.prototype?.isReactComponent)return
      class Guard extends Component{
        constructor(...args){super(...args);this.state={failed:false}}
        static getDerivedStateFromError(){return {failed:true}}
        render(){return this.state.failed?null:this.props.children}
      }
      const state={host,render,slots:[]}
      state.wrapper=function(){
        const base=render.call(this)
        if(!base||this.state?.hasError||!state.slots.length)return base
        let rows=state.slots.map(({id,slot})=>({$$typeof:Symbol.for('react.portal'),key:'agu-'+id,
          containerInfo:slot,implementation:null,children:element(Row,{cascadeId:id,surface:'sidebar',variant:'sidebar'})}))
        for(const ctx of contexts){
          const provider=current(ctx)
          if(!provider?.memoizedProps||!provider.type)return base
          rows=element(provider.type,{value:provider.memoizedProps.value,children:rows})
        }
        return [base,element(Guard,{children:rows},'agu-rows')]
      }
      bridge=state
      host.render=state.wrapper
    }
    const old=new Map(bridge.slots.map(s=>[s.id,s.slot]))
    bridge.slots=Array.from(list.querySelectorAll('.agu-row'),fallback=>{
      const id=fallback.dataset.aguId,slot=old.get(id)||make('div','agu-native')
      fallback.before(slot)
      return {id,slot}
    })
    bridge.host.forceUpdate()
  }

  function position(el,x,y){
    document.body.append(el)
    el.style.left=Math.max(4,Math.min(x,innerWidth-el.offsetWidth-5))+'px'
    el.style.top=Math.max(4,Math.min(y,innerHeight-el.offsetHeight-5))+'px'
  }
  const tip=make('div','agu-tip'),menu=make('div','agu-popup')
  menu.role='menu'
  let timer
  function toast(msg,x,y){
    clearTimeout(timer);tip.textContent=msg;position(tip,x,y);timer=setTimeout(()=>tip.remove(),1600)
  }
  function stop(e){e.preventDefault();e.stopImmediatePropagation()}
  window.addEventListener('click',e=>{
    if(!(e.ctrlKey||(mac&&e.metaKey))||e.button!==0)return
    const raw=link(e)
    if(!/^https?:\/\//i.test(raw))return
    let url
    try{url=new URL(raw)}catch{return}
    stop(e)
    Promise.resolve(window.electronNative.openExternal(url.href)).catch(()=>toast('无法打开浏览器',e.clientX,e.clientY))
  },true)
  window.addEventListener('contextmenu',e=>{
    menu.remove()
    const conversation=e.target.closest?.('[data-testid="conversation-row-sidebar"],.agu-row')
    if(conversation&&handleConversation(conversation,e))return
    let path,rel
    try{
      path=localPath(link(e))
      if(!path)return
      providers(e.target)
      rel=relative(path,e.target.closest('[data-cascade-id]')?.dataset.cascadeId||activeId())
    }catch{return}
    stop(e)
    menu.replaceChildren()
    menu.style.colorScheme=document.documentElement.classList.contains('dark')?'dark':'light'
    const add=(name,icon,fn)=>{
      const item=button('agu-item',icon,name)
      item.append(name);item.role='menuitem'
      item.disabled=!fn
      if(!fn)item.title='无法确定当前工作区的相对路径'
      item.onclick=async()=>{
        menu.remove()
        try{await fn();if(icon!=='folder')toast('已复制',e.clientX,e.clientY)}
        catch{toast('操作失败',e.clientX,e.clientY)}
      }
      menu.append(item)
    }
    add('复制路径','copy',()=>navigator.clipboard.writeText(path))
    add('复制相对路径','relative',rel&&(()=>navigator.clipboard.writeText(rel)))
    add(revealLabel,'folder',()=>window.electronNative.revealInFilePicker(fileUrl(path)))
    position(menu,e.clientX,e.clientY)
    menu.firstChild.focus({preventScroll:true})
  },true)
  window.addEventListener('pointerdown',e=>{if(!menu.contains(e.target))menu.remove()},true)
  menu.onfocusout=e=>{if(!menu.contains(e.relatedTarget))menu.remove()}
  window.addEventListener('blur',()=>{menu.remove();tip.remove()})
  window.addEventListener('scroll',e=>{if(!menu.contains(e.target))menu.remove()},true)
  menu.onkeydown=e=>{
    const items=[...menu.querySelectorAll('button:enabled')]
    if(['ArrowUp','ArrowDown'].includes(e.key)){stop(e);items[(items.indexOf(e.target)+(e.key==='ArrowUp'?-1:1)+items.length)%items.length].focus()}
  }
  const activity=button('agu-btn','activity','活动视图')
  const quota=button('agu-btn','quota','查看剩余额度')
  const list=make('div','agu-list')
  let enabled=localStorage.getItem('ag-ui.activity')==='yes',hidden,signature=''
  const folded=new Set()
  const ms=t=>Number(t?.seconds||0)*1000
  // Read the entire native list, including rows outside the virtual viewport.
  function pinnedRanks(){
    const order=new Map()
    for(let n=current(fiber(hidden));n;n=n.return){
      const items=n.memoizedProps?.items
      if(!Array.isArray(items))continue
      for(const item of items){
        if(item?.type==='row'&&item.groupId==='pinned'&&item.cascadeId&&!order.has(item.cascadeId)){
          order.set(item.cascadeId,order.size)
        }
      }
      if(order.size)break
    }
    return order
  }
  function render(){
    const now=new Date(),today=new Date(now.getFullYear(),now.getMonth(),now.getDate())
    const ago=n=>new Date(today.getFullYear(),today.getMonth(),today.getDate()-n).getTime()
    const names=['已固定','需要处理','进行中','未读','今天','昨天','过去 7 天','过去 30 天','更早']
    const groups=names.map(()=>[])
    const ranks=pinnedRanks()
    const selected=activeId(),state=store?.getState()?.trajectorySummaries
    const waiting=new Set()
    for(const s of Object.values(state?.summaries||{})){
      if(!s.killed&&s.waitingSteps?.length&&s.trajectoryMetadata?.parentConversationId)waiting.add(s.trajectoryMetadata.parentConversationId)
    }
    for(const [id,s] of Object.entries(state?.summaries||{})){
      const a=s.annotations||{},m=s.trajectoryMetadata||{}
      const title=a.title?.trim()||s.summary?.trim()
      if(!title||a.archived||m.parentConversationId||m.subagentSpec||m.isBattleModeFork||m.sourceMetadata?.hideFromConversationList||[22,23].includes(s.trajectoryType))continue
      const time=ms(s.lastModifiedTime)||ms(s.lastUserInputTime)||ms(s.createdTime)
      const busy=!s.killed&&([2,3,4].includes(s.status)||s.hasRunningSubagents||s.notFullyIdle||state.pendingWorking?.[id])
      const unread=a.markedAsUnread||(!s.offlineRemoteControlCache&&ms(s.lastModifiedTime)>ms(a.lastUserViewTime))
      const i=!s.killed&&(s.waitingSteps?.length||waiting.has(id))?0:busy?1:unread&&selected!==id?2:time>=today?3:time>=ago(1)?4:time>=ago(6)?5:time>=ago(29)?6:7
      const isPinned=a.pinned===true
      groups[isPinned?0:i+1].push({id,title,time,status:i,rank:isPinned?ranks.get(id):undefined})
    }
    const key=JSON.stringify([groups,selected,...folded,Math.floor(+now/60000)])
    if(key===signature){
      if(!bridge&&hidden?.querySelector(nativeSelector))mountNativeRows()
      return
    }
    signature=key
    const fragment=document.createDocumentFragment()
    groups.forEach((rows,i)=>{
      if(!rows.length)return
      const head=button('agu-head','arrow',names[i])
      head.append(names[i])
      head.setAttribute('aria-expanded',String(!folded.has(i)))
      head.append(make('small','',rows.length))
      head.onclick=()=>{if(folded.has(i))folded.delete(i);else folded.add(i);render()}
      fragment.append(head)
      if(folded.has(i))return
      rows.sort((x,y)=>((x.rank??Infinity)-(y.rank??Infinity))||y.time-x.time)
      for(const {id,title,time,status} of rows){
        const row=make('a','agu-row')
        row.href='/c/'+encodeURIComponent(id)
        row.title=title
        row.dataset.aguId=id
        row.setAttribute('aria-current',String(selected===id))
        const minutes=Math.max(0,Math.floor((now-time)/60000))
        if(status<3)row.append(make('i',['wait','run',''][status]))
        row.append(make('span','',title),make('small','',!time?'':minutes<1?'刚刚':minutes<60?minutes+'m':minutes<1440?Math.floor(minutes/60)+'h':Math.floor(minutes/1440)+'d'))
        row.onclick=e=>{
          if(e.ctrlKey||e.metaKey||e.shiftKey)return
          const original=test('conversation-list-sidebar')?.querySelector('[data-cascade-id="'+CSS.escape(id)+'"] a[href]')
          if(original){stop(e);original.click()}
          else if(router){stop(e);router.navigate({to:'/c/$cascadeId',params:{cascadeId:id}})}
        }
        fragment.append(row)
      }
    })
    if(!fragment.childNodes.length)fragment.append(make('div','agu-head',store?'暂无会话':'正在读取会话…'))
    const scroll=list.scrollTop
    list.replaceChildren(fragment)
    list.scrollTop=scroll
    mountNativeRows()
  }
  function mountUninstall(){
    const sidebar=test('settings-sidebar')
    if(!sidebar||sidebar.querySelector('#agu-remove'))return
    const box=make('div','agu-settings-patch')
    const guard=make('button','','模型路由守卫')
    guard.type='button'
    guard.id='agu-guard'
    guard.title='拦截静默回退至 Helium，点击切换 Neon (High) / Neon (XHigh) / 暂停'
    guard.setAttribute('aria-label','切换模型路由守卫档位')
    guard.insertAdjacentHTML('afterbegin','<svg width="16" height="16" viewBox="0 0 24 24" stroke="currentColor" fill="none" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg>')
    guard.append(make('b','',document.documentElement.dataset.aguGuard||'Neon (High)'))
    const remove=make('button','','一键卸载')
    remove.type='button'
    remove.id='agu-remove'
    remove.setAttribute('aria-label','一键卸载 Antigravity UI 界面补丁')
    remove.insertAdjacentHTML('afterbegin','<svg width="16" height="16" viewBox="0 0 24 24" stroke="currentColor" fill="none" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7m4-7v7"/></svg>')
    box.append(make('span','','Antigravity UI · 界面补丁'),guard,remove)
    sidebar.append(box)
  }
  function mount(){
    mountUninstall()
    const native=test('conversation-list-sidebar'),search=test('sidebar-search-button'),settings=test('settings-button')
    if(!native){if(hidden){hidden.classList.remove('agu-hide');list.remove();clearNativeRows();hidden=null;signature=""}return}
    if(!store||!cloud||!router||!activity.isConnected)providers(native.querySelector('[data-cascade-id]')||native)
    if(!activity.isConnected){
      const dest=search||test('sidebar-toggle')
      if(dest)dest.before(activity)
      else test('sidebar-navigation-items')?.prepend(activity)
    }
    if(settings){
      const host=settings.parentElement
      if(getComputedStyle(host).position==='static')host.style.position='relative'
      if(!settings.classList.contains('agu-settings'))settings.classList.add('agu-settings')
      if(quota.previousElementSibling!==settings){
        quota.classList.add('agu-quota-trigger')
        settings.after(quota)
        sizeObserver.disconnect()
        sizeObserver.observe(settings)
        sizeObserver.observe(host)
      }
      alignQuota()
      const label=test('model-selector-trigger-label')?.textContent||''
      if(label!==meterModel||!lastRead||Date.now()-lastRead>60000){
        meterModel=label
        lastRead=Date.now()
        usage().then(()=>{paintMeter();if(card.isConnected)renderCard()})
      }
    }else if(quota.isConnected){sizeObserver.disconnect();quota.remove();dismiss()}
    activity.setAttribute('aria-pressed',String(enabled))
    if(hidden&&(!enabled||native!==hidden)){hidden.classList.remove('agu-hide');list.remove();clearNativeRows();hidden=null;signature=""}
    if(enabled){
      if(!hidden){hidden=native;native.after(list);native.classList.add('agu-hide')}
      render()
    }
  }
  activity.onclick=()=>{
    enabled=!enabled
    localStorage.setItem('ag-ui.activity',enabled?'yes':'no')
    tip.remove()
    mount()
  }
  window.addEventListener('keydown',e=>{
    if(e.key==='Escape'&&(menu.isConnected||tip.isConnected)){stop(e);menu.remove();tip.remove()}
    else if(e.ctrlKey&&e.altKey&&!e.shiftKey&&e.code==='KeyU'&&!e.repeat&&activity.isConnected){stop(e);activity.click()}
  },true)
  let cached,stale=false,stamp=0,pending,meterModel='',lastRead=0
  function alignQuota(){
    const settings=quota.previousElementSibling
    if(!settings||settings.dataset.testid!=='settings-button')return
    const top=settings.offsetTop+Math.round((settings.offsetHeight-28)/2)+'px'
    const left=settings.offsetLeft+settings.offsetWidth+5+'px'
    if(quota.style.top!==top)quota.style.top=top
    if(quota.style.left!==left)quota.style.left=left
    if(card.isConnected)syncCardAnchor()
  }
  const sizeObserver=new ResizeObserver(alignQuota)
  const circle='M16 3.5 A12.5 12.5 0 1 1 16 28.5 A12.5 12.5 0 1 1 16 3.5'
  const segments=['M6.4244 7.9652 A12.5 12.5 0 0 1 25.5756 7.9652','M3.6899 13.8294 A12.5 12.5 0 1 0 28.3101 13.8294']
  function quotaGroups(){
    const groups=[]
    for(const g of Array.isArray(cached?.groups)?cached.groups:[]){
      const rows=[]
      for(const b of Array.isArray(g?.buckets)?g.buckets:[]){
        const fraction=b?.remaining?.value
        if(b?.remaining?.case!=='remainingFraction'||!Number.isFinite(fraction)||fraction<0||fraction>1)continue
        const label=String(b.displayName||b.bucketId||'额度')
        const key=label+' '+(b.bucketId||'')
        const order=/week|每周|周限|7[ _-]?(d|天)/i.test(key)?1:/(five|5)[ _-]?(h|小时)/i.test(key)?0:2
        const name=['5 小时用量上限','每周限额'][order]||label
        const at=typeof b.resetTime==='string'?Date.parse(b.resetTime):ms(b.resetTime)
        rows.push({order,name,at,percent:Math.round(fraction*100)})
      }
      if(rows.length)groups.push({name:String(g.displayName||'Antigravity'),rows:rows.sort((a,b)=>a.order-b.order)})
    }
    return groups
  }
  function paintMeter(){
    const groups=quotaGroups()
    const name=meterModel.match(/gemini|claude|gpt/i)?.[0].toLowerCase()
    const group=name?groups.find(g=>g.name.toLowerCase().includes(name))||
      groups.find(g=>!/gemini|claude|gpt/i.test(g.name)):groups[0]
    const rows=group?.rows||[]
    const mode=rows.length>1?'dual':rows.length?'single':'empty'
    if(quota.dataset.mode!==mode){
      quota.dataset.mode=mode
      delete quota.dataset.part
      const paths=mode==='dual'?segments:[circle]
      quota.firstChild.innerHTML=paths.map(d=>'<g><path d="'+d+'" stroke="var(--agu-track)"/>'+
        (mode==='empty'?'':'<path class="agu-arc" d="'+d+'" pathLength="100" stroke-dasharray="100"/>')+'</g>').join('')+icons.quota
    }
    quota.querySelectorAll('.agu-arc').forEach((el,i)=>{
      const n=rows[i].percent
      el.setAttribute('stroke-dashoffset',String(100-n))
      el.style.visibility=n?'visible':'hidden'
      el.toggleAttribute('data-low',n>0&&n<15)
    })
    quota.setAttribute('aria-description',group?[group.name,...rows.map(r=>r.name+'剩余 '+r.percent+'%')].join('，'):'暂无额度数据')
  }
  paintMeter()
  quota.onpointermove=e=>{
    if(quota.dataset.mode!=='dual')return
    const r=quota.getBoundingClientRect(),y=e.clientY-r.top
    if(y<9||y>13)quota.dataset.part=y<9?'0':'1'
    else delete quota.dataset.part
  }
  quota.onpointerleave=quota.onpointercancel=()=>delete quota.dataset.part
  for(const kind of ['pointerdown','mousedown','mouseup','pointerup'])quota.addEventListener(kind,e=>e.stopPropagation())
  async function usage(force=false){
    const queries=Object.values(store?.getState()?.modelQuotaApi?.queries||{}).sort((a,b)=>b.fulfilledTimeStamp-a.fulfilledTimeStamp)
    const recent=queries.find(q=>Array.isArray(q.data?.groups)&&!q.data.readFailed&&q.data.isInitialized!==false)
    if(recent?.fulfilledTimeStamp>stamp){stamp=recent.fulfilledTimeStamp;cached=recent.data;stale=false}
    if(force||Date.now()-stamp>60000){
      const service=cloud||recent?.originalArgs
      if(service?.retrieveUserQuotaSummary){
        pending??=Promise.resolve().then(()=>service.retrieveUserQuotaSummary(force)).then(r=>{
          if(!r?.response||r.response.readFailed){stale=!!cached;return}
          cached=r.response;stamp=Date.now();stale=false
        }).finally(()=>{pending=null})
        try{await pending}catch{stale=!!cached}
      }
    }
  }
  const card=make('div','agu-quota')
  card.role='dialog'
  card.setAttribute('aria-label','剩余额度')
  const resetTip=make('div','agu-reset')
  resetTip.role='tooltip'
  resetTip.id='agu-reset-time'
  let resetTimer,resetRow
  function hideReset(){
    clearTimeout(resetTimer)
    resetRow?.removeAttribute('aria-describedby')
    resetRow?.removeAttribute('data-active')
    resetRow=null
    resetTip.remove()
  }
  function selectPeriod(line,at,delay){
    hideReset()
    resetRow=line
    line.setAttribute('data-active','')
    if(!Number.isFinite(at)||at<=0)return
    if(delay)resetTimer=setTimeout(()=>showReset(line,at),delay)
    else showReset(line,at)
  }
  function showReset(line,at){
    if(resetRow!==line||!card.contains(line)||!card.isConnected)return
    const left=at-Date.now()
    const minutes=Math.ceil(left/60000)
    const days=Math.floor(minutes/1440),hours=Math.floor(minutes%1440/60),mins=minutes%60
    const duration=[days&&days+' 天',hours&&hours+' 小时',mins&&mins+' 分钟'].filter(Boolean).join(' ')
    resetTip.textContent=left<=0?'已到重置时间，请刷新额度':left<60000?'不到 1 分钟后重置':duration+'后重置'
    line.setAttribute('aria-describedby',resetTip.id)
    if(!resetTip.isConnected)document.body.append(resetTip)
    const r=line.getBoundingClientRect(),box=card.getBoundingClientRect()
    const w=resetTip.offsetWidth,h=resetTip.offsetHeight
    let x=box.right+8,y=r.top+(r.height-h)/2
    if(x+w>innerWidth-5){
      if(box.left>w+12)x=box.left-w-8
      else{x=r.right-w;y=r.top>h+12?r.top-h-6:r.bottom+6}
    }
    resetTip.style.left=Math.round(Math.max(5,Math.min(innerWidth-w-5,x)))+'px'
    resetTip.style.top=Math.round(Math.max(5,Math.min(innerHeight-h-5,y)))+'px'
    if(at&&left>0)resetTimer=setTimeout(()=>showReset(line,at),left<60000?left+10:left%60000+20)
  }
  card.addEventListener('scroll',hideReset)
  let closeTimer,pinned=false
  function dismiss(){
    hideReset();clearTimeout(closeTimer);card.remove();pinned=false
    quota.setAttribute('aria-expanded','false')
  }
  function scheduleClose(){if(!pinned)closeTimer=setTimeout(dismiss,220)}
  let anchorKey=''
  function syncCardAnchor(){
    const r=quota.getBoundingClientRect()
    const key=[r.left,r.top,r.width,r.height,innerWidth,innerHeight].join(',')
    if(key!==anchorKey){
      hideReset()
      placeCard()
    }
  }
  function placeCard(){
    const r=quota.getBoundingClientRect()
    card.style.colorScheme=document.documentElement.classList.contains('dark')?'dark':'light'
    card.style.maxHeight=''
    if(!card.isConnected)document.body.append(card)
    anchorKey=[r.left,r.top,r.width,r.height,innerWidth,innerHeight].join(',')
    // Codex footer placement: top, centered on the trigger, shifted only at viewport edges.
    const center=r.left+(r.width-card.offsetWidth)/2
    card.style.left=Math.max(6,Math.min(center,innerWidth-card.offsetWidth-6))+'px'
    const above=r.top-13,below=innerHeight-r.bottom-13
    const up=above>=card.offsetHeight||above>=below
    card.style.maxHeight=Math.max(1,up?above:below)+'px'
    card.style.top=(up?r.top-card.offsetHeight-7:r.bottom+7)+'px'
  }
  async function showCard(force=false){
    clearTimeout(closeTimer)
    quota.setAttribute('aria-expanded','true')
    if(!card.isConnected){card.replaceChildren(make('section','','正在读取额度…'));placeCard()}
    await usage(force)
    paintMeter()
    if(card.isConnected)renderCard()
  }
  function renderCard(){
    const body=document.createDocumentFragment()
    for(const group of quotaGroups()){
      const section=make('section','')
      const label=group.name.replace(/ models$/i,'').replace(/ and /g,' / ')
      section.append(make('header','','额度来源：'+label),make('div','agu-rule'))
      const lines=[]
      for(const {name,at,percent} of group.rows){
        const line=make('div','agu-line')
        line.append(make('span','',name),make('span','','剩余 '+percent+'%'))
        line.tabIndex=0
        line.onmouseenter=()=>selectPeriod(line,at,350)
        line.onfocus=()=>selectPeriod(line,at,0)
        line.onkeydown=e=>{
          if(!['ArrowDown','ArrowUp'].includes(e.key))return
          stop(e)
          const rows=[...card.querySelectorAll('.agu-line')]
          rows[(rows.indexOf(line)+(e.key==='ArrowDown'?1:-1)+rows.length)%rows.length].focus()
        }
        line.onmouseleave=line.onblur=()=>{if(resetRow===line)hideReset()}
        lines.push(line)
      }
      if(lines.length){
        if(body.childNodes.length)body.append(make('div','agu-rule'))
        section.append(...lines);body.append(section)
      }
    }
    if(!body.childNodes.length)body.append(make('section','',cached?.description||'暂无额度数据'))
    const foot=make('div','agu-foot')
    const manage=make('button','','管理用量')
    manage.onclick=()=>{
      const trigger=test('model-selector-trigger')||test('model-selector-trigger-label')?.closest('button')
      if(!trigger){toast('当前页面没有模型选择器',10,innerHeight-90);return}
      dismiss()
      if(!test('model-selector-view-usage'))trigger.click()
      let count=0
      const wait=setInterval(()=>{
        const sub=test('model-selector-view-usage')
        if(sub){clearInterval(wait);sub.focus();sub.click()}
        else if(++count>=20)clearInterval(wait)
      },50)
    }
    const refresh=button('','refresh','刷新额度')
    refresh.onclick=()=>{refresh.disabled=true;showCard(true)}
    foot.append(manage)
    if(stale||(stamp&&Date.now()-stamp>60000))foot.append(make('small','','缓存数据'))
    foot.append(refresh)
    hideReset();body.append(make('div','agu-rule'),foot);card.replaceChildren(body);placeCard()
  }
  quota.setAttribute('aria-haspopup','dialog')
  quota.onmouseenter=()=>showCard()
  quota.onmouseleave=scheduleClose
  quota.onclick=e=>{stop(e);if(pinned)dismiss();else{pinned=true;showCard()}}
  card.onmouseenter=()=>clearTimeout(closeTimer)
  card.onmouseleave=scheduleClose
  window.addEventListener('pointerdown',e=>{if(!card.contains(e.target)&&!quota.contains(e.target))dismiss()},true)
  window.addEventListener('keydown',e=>{if(e.key==='Escape'&&card.isConnected){stop(e);dismiss()}},true)
  window.addEventListener('blur',dismiss)
  window.addEventListener('resize',()=>{if(card.isConnected)syncCardAnchor()})
  activity.onmouseenter=activity.onfocus=()=>{
    const r=activity.getBoundingClientRect()
    clearTimeout(timer);tip.textContent='活动视图    Ctrl+Alt+U';position(tip,r.left,r.bottom+5)
  }
  activity.onmouseleave=activity.onblur=()=>tip.remove()

  // Antigravity reserves an icon slot even if the native file icon is empty.
  const pills='[data-testid="conversation-view"] .inline-pill[data-uri]'
  function tidyPill(pill){
    if(!pill.matches(pills))return
    const icon=pill.querySelector(':scope > span.inline-flex.shrink-0,:scope > span > span.inline-block.shrink-0')
    if(!icon)return
    let path
    try{path=localPath(pill.dataset.uri)}catch{return}
    if(!path)return
    const directory=path.endsWith(sep)||!path.split(sep).pop().includes('.')
    const visible=icon.querySelector('svg,img,.google-symbols')||icon.textContent.trim()||Array.from(icon.children).some(el=>getComputedStyle(el).backgroundImage!=='none')
    if(directory||!visible)icon.classList.add('agu-empty-icon')
    else icon.classList.remove('agu-empty-icon')
  }
  document.querySelectorAll(pills).forEach(tidyPill)
  new MutationObserver(records=>{
    for(const record of records)for(const el of record.addedNodes){
      if(el.nodeType!==1)continue
      const pill=el.closest(pills)
      if(pill)tidyPill(pill)
      else el.querySelectorAll(pills).forEach(tidyPill)
    }
  }).observe(document.body,{childList:true,subtree:true})

  mount()
  setInterval(mount,1000)
}
