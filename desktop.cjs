// Runs in the desktop main process. Never accept a path or command from the page.
;(()=>{
  const {app,ipcMain,dialog,BrowserWindow}=require('electron')
  const path=require('node:path'),fs=require('original-fs'),crypto=require('node:crypto')
  const expected='__AG_MANAGER_SHA256__'
  const mac=process.platform==='darwin'
  const root=mac?path.resolve(process.resourcesPath,'../..'):path.dirname(process.execPath)
  const helper=path.join(mac?path.dirname(root):process.resourcesPath,'AG-UI-'+expected+(mac?'':'.exe'))
  let busy=false
  ipcMain.handle('ag-ui:remove',async event=>{
    const frame=event.senderFrame,win=BrowserWindow.fromWebContents(event.sender)
    if(busy||!win||frame!==event.sender.mainFrame||!/^http:\/\/127\.0\.0\.1:\d+\//.test(frame.url))return
    busy=true
    try{
      const answer=await dialog.showMessageBox(win,{
        type:'question',buttons:['取消','退出并卸载'],defaultId:0,cancelId:0,
        title:'Antigravity UI',message:'卸载 Antigravity UI 界面补丁？',
        detail:mac?'退出后将补丁副本移到废纸篓，保留原版应用、会话和设置。':'请先保存工作。退出后将还原原始应用文件，保留会话和设置。'
      })
      if(answer.response!==1)return
      if(crypto.createHash('sha256').update(fs.readFileSync(helper)).digest('hex')!==expected)throw Error('Unverified helper')
      const child=require('node:child_process').spawn(helper,['-action','desktop-remove','-app',root],{windowsHide:true,detached:true,stdio:'ignore'})
      await new Promise((resolve,reject)=>{child.once('error',reject);child.once('spawn',resolve)})
      child.unref()
      app.quit()
    }catch{
      dialog.showErrorBox('Antigravity UI','无法启动已校验的卸载程序。请使用独立管理器卸载。')
    }finally{busy=false}
  })
})()
