const { contextBridge, ipcRenderer: r } = require('electron');
if (location.href.startsWith('app://paker/')) {
  contextBridge.exposeInMainWorld('pakerFolder', (a) => r.invoke('paker-folder', a));
  if (location.pathname.startsWith('/debloat/')) contextBridge.exposeInMainWorld('pakerDebloat', { tvStop: () => r.invoke('tv-stop'), freeUsb: () => r.invoke('free-usb') });
}
