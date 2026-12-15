export default () => ({
  name: "Lite App",
  identifier: "app.lite.template",
  slug: "lite-app-template",
  version: "0.1.0",
  out: "build",
  // Generate keys via `go tool mygo keygen`:
  // - paste mygo-update.pub into publicKey below
  // - save mygo-update.key in GitHub Secrets as MYGO_UPDATER_PRIVATE_KEY (never commit it!)
  updates: {
    publicKey: "",
    github: "11ximi/lite-app-template",
  },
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
