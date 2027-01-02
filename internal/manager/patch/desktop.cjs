// Runs in the desktop main process. Never accept a path or command from the page.
;(()=>{
  const {app,ipcMain,dialog,BrowserWindow}=require('electron')
  const path=require('node:path'),fs=require('original-fs'),crypto=require('node:crypto'),cp=require('node:child_process')
  const expected='__AG_MANAGER_SHA256__'
  const mac=process.platform==='darwin'
  const root=mac?path.resolve(process.resourcesPath,'../..'):path.dirname(process.execPath)
  const helper=path.join(mac?path.dirname(root):process.resourcesPath,'AG-UI-'+expected+(mac?'':'.exe'))
  const isLocalMain=frame=>{
    try{const u=new URL(frame?.url||'');return u.protocol==='http:'&&u.hostname==='127.0.0.1'&&u.port!==''}catch{return false}
  }
  const trusted=event=>{
    const frame=event.senderFrame,win=BrowserWindow.fromWebContents(event.sender)
    return win&&frame===event.sender.mainFrame&&isLocalMain(frame)?win:null
  }
  const verifyHelper=()=>{
    if(crypto.createHash('sha256').update(fs.readFileSync(helper)).digest('hex')!==expected)throw Error('Unverified helper')
  }
  let busy=false
  ipcMain.handle('ag-ui:guard',async(event,mode)=>{
    if(!trusted(event))return null
    try{
      verifyHelper()
      const act=mode==='cycle'?'guard-cycle':'guard-status'
      const out=await new Promise((resolve,reject)=>cp.execFile(helper,['-action',act,'-app',root],{windowsHide:true,timeout:5000},(err,stdout)=>err?reject(err):resolve(stdout)))
      return JSON.parse(out)
    }catch{return null}
  })
  ipcMain.handle('ag-ui:remove',async event=>{
    const win=trusted(event)
    if(busy||!win)return
    busy=true
    try{
      const answer=await dialog.showMessageBox(win,{
        type:'question',buttons:['取消','退出并卸载'],defaultId:0,cancelId:0,
        title:'Antigravity UI',message:'卸载 Antigravity UI 界面补丁？',
        detail:mac?'退出后将补丁副本移到废纸篓并清理路由守卫钩子，保留原版应用、会话和设置。':'请先保存工作。退出后将还原原始应用文件并清理路由守卫钩子，保留会话和设置。'
      })
      if(answer.response!==1)return
      verifyHelper()
      const child=cp.spawn(helper,['-action','desktop-remove','-app',root],{windowsHide:true,detached:true,stdio:'ignore'})
      await new Promise((resolve,reject)=>{child.once('error',reject);child.once('spawn',resolve)})
      child.unref()
      app.quit()
    }catch{
      dialog.showErrorBox('Antigravity UI','无法启动已校验的卸载程序。请使用独立管理器卸载。')
    }finally{busy=false}
  })
})()
