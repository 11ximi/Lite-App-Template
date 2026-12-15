// Paste the contents of mygo-update.pub here to enable signed updates.
// Keep mygo-update.key in the MYGO_UPDATER_PRIVATE_KEY release secret.
const publicKey = "";

export default () => ({
  name: "Lite App",
  identifier: "app.lite.template",
  slug: "lite-app-template",
  version: "0.1.0",
  out: "build",
  updates: publicKey ? { publicKey, github: "11ximi/Lite-App-Template" } : undefined,
  windows: {
    displayName: "Lite App",
    installDirName: "Lite App",
  },
  macos: {
    minimumSystemVersion: "13.0",
    signingIdentity: "-",
  },
  linux: {
    comment: "Lite App desktop application",
    webview: false,
  },
});
