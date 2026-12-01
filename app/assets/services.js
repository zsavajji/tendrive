// The guide to registering an OAuth app (site/, on GitHub Pages), for the "How to create your key" rows: the
// service's own page (site/<lang>/keys/<type>.md) in the phone's language (uiLanguage, from main.cpp) when the
// guide has it, else English.
var guideLanguages = ["it", "fr", "pl", "ru", "uk", "vi", "hi", "id"];

function guideUrl(page) {
    var lang = typeof uiLanguage != "undefined" && guideLanguages.indexOf(uiLanguage) >= 0 ? uiLanguage + "/" : "";
    return "https://zsavajji.github.io/tendrive/" + lang + page;
}

function keysGuideUrl(type) {
    return guideUrl("keys/" + type);
}

// The eleven services Tendrive can add: one table. The fields are rclone's own option names (docs/protocol.md,
// "What remote.create takes"); an OAuth service has only the optional key of the account itself (client_id and
// client_secret, `ownKey`), its default being Settings' (docs/protocol.md, "OAuth keys"). Not a library (no
// .pragma): lupdate cannot read those, and qsTr needs the importing document.
//
// icon:    the service's glyph (white on transparent)
// base:    the account's default name, before a number is added when it is taken (no spaces)
// oauth:   signs in through the browser page; `remote.signin` signs an existing account in again
// fields:  key (the option name), label, kind (text, password, number, switch, choice, file),
//          required, options (a choice: [{text, value}]), hint, ownKey (the account's own OAuth key: the
//          form shows it apart, and the account's details do not list it)
function ownKeyFields() {
    return [
        { key: "client_id", label: qsTr("Client ID for this account only (optional)"), kind: "text", ownKey: true },
        { key: "client_secret", label: qsTr("Client secret for this account only (optional)"), kind: "password", ownKey: true }
    ];
}

function list() {
    return [
        { type: "drive", icon: "asset:///images/svc_drive.png", base: "GoogleDrive", title: qsTr("Google Drive"), oauth: true, fields: ownKeyFields() },
        { type: "onedrive", icon: "asset:///images/svc_onedrive.png", base: "MyOneDrive", title: qsTr("OneDrive"), oauth: true, fields: ownKeyFields() },
        { type: "dropbox", icon: "asset:///images/svc_dropbox.png", base: "MyDropbox", title: qsTr("Dropbox"), oauth: true, fields: ownKeyFields() },
        { type: "box", icon: "asset:///images/svc_box.png", base: "MyBox", title: qsTr("Box"), oauth: true, fields: ownKeyFields() },
        { type: "yandex", icon: "asset:///images/svc_yandex.png", base: "YandexDisk", title: qsTr("Yandex Disk"), oauth: true, fields: ownKeyFields() },
        { type: "mega", icon: "asset:///images/svc_mega.png", base: "Mega", title: qsTr("MEGA"), oauth: false, fields: [
            { key: "user", label: qsTr("Email"), kind: "text", required: true },
            { key: "pass", label: qsTr("Password"), kind: "password", required: true }
        ] },
        { type: "webdav", icon: "asset:///images/svc_webdav.png", base: "WebDAV", title: qsTr("WebDAV"), oauth: false, fields: [
            { key: "url", label: qsTr("Address"), kind: "text", required: true, hint: "https://" },
            { key: "vendor", label: qsTr("Server"), kind: "choice", options: [
                { text: qsTr("Other"), value: "other" },
                { text: qsTr("Nextcloud"), value: "nextcloud" },
                { text: qsTr("ownCloud"), value: "owncloud" },
                { text: qsTr("SharePoint"), value: "sharepoint" },
                { text: qsTr("Fastmail"), value: "fastmail" }
            ] },
            { key: "user", label: qsTr("User name"), kind: "text" },
            { key: "pass", label: qsTr("Password"), kind: "password" }
        ] },
        { type: "ftp", icon: "asset:///images/svc_ftp.png", base: "FTP", title: qsTr("FTP"), oauth: false, fields: [
            { key: "host", label: qsTr("Host"), kind: "text", required: true },
            { key: "port", label: qsTr("Port"), kind: "number", hint: "21" },
            { key: "user", label: qsTr("User name"), kind: "text" },
            { key: "pass", label: qsTr("Password"), kind: "password" },
            { key: "folder", label: qsTr("Folder (optional)"), kind: "text", hint: "/srv/files" },
            { key: "tls", label: qsTr("Encrypt the whole connection (implicit TLS)"), kind: "switch" },
            { key: "explicit_tls", label: qsTr("Encrypt with explicit TLS (FTPS)"), kind: "switch" }
        ] },
        { type: "sftp", icon: "asset:///images/svc_sftp.png", base: "SFTP", title: qsTr("SFTP"), oauth: false, fields: [
            { key: "host", label: qsTr("Host"), kind: "text", required: true },
            { key: "port", label: qsTr("Port"), kind: "number", hint: "22" },
            { key: "user", label: qsTr("User name"), kind: "text" },
            { key: "pass", label: qsTr("Password"), kind: "password" },
            { key: "key_file", label: qsTr("Private key file"), kind: "file" },
            { key: "key_file_pass", label: qsTr("Key passphrase"), kind: "password" },
            { key: "folder", label: qsTr("Folder (optional)"), kind: "text", hint: "/srv/files" }
        ] },
        { type: "smb", icon: "asset:///images/svc_smb.png", base: "SMB", title: qsTr("SMB (Windows share)"), oauth: false, fields: [
            { key: "host", label: qsTr("Host"), kind: "text", required: true },
            { key: "port", label: qsTr("Port"), kind: "number", hint: "445" },
            { key: "user", label: qsTr("User name"), kind: "text" },
            { key: "pass", label: qsTr("Password"), kind: "password" },
            { key: "domain", label: qsTr("Domain"), kind: "text", hint: "WORKGROUP" },
            { key: "folder", label: qsTr("Folder (optional)"), kind: "text", hint: "share/folder" }
        ] },
        { type: "s3", icon: "asset:///images/svc_s3.png", base: "S3", title: qsTr("S3 storage"), oauth: false, fields: [
            { key: "provider", label: qsTr("Provider"), kind: "choice", options: [
                { text: qsTr("Amazon S3"), value: "AWS" },
                { text: qsTr("Cloudflare R2"), value: "Cloudflare" },
                { text: qsTr("Wasabi"), value: "Wasabi" },
                { text: qsTr("MinIO"), value: "Minio" },
                { text: qsTr("Other"), value: "Other" }
            ] },
            { key: "access_key_id", label: qsTr("Access key ID"), kind: "text", required: true },
            { key: "secret_access_key", label: qsTr("Secret access key"), kind: "password", required: true },
            { key: "region", label: qsTr("Region"), kind: "text" },
            { key: "endpoint", label: qsTr("Endpoint"), kind: "text", hint: "https://" }
        ] }
    ];
}

// The service of an account type, or null.
function byType(type) {
    var all = list();
    for (var i = 0; i < all.length; i++) {
        if (all[i].type == type) {
            return all[i];
        }
    }
    return null;
}

// Where an OAuth service's client key comes from, as clients.get says (docs/protocol.md, "OAuth keys").
function keySourceText(source) {
    if (source == "user") {
        return qsTr("Your key");
    }
    return qsTr("No key");
}

// The name of an account of this type that is not taken: GoogleDrive, GoogleDrive2, ...
// `taken` is an array of the existing names. Names are compared without regard to case.
function freeName(base, taken) {
    var lower = [];
    for (var i = 0; i < taken.length; i++) {
        lower.push(String(taken[i]).toLowerCase());
    }
    var name = base;
    var n = 1;
    while (lower.indexOf(name.toLowerCase()) >= 0) {
        n++;
        name = base + n;
    }
    return name;
}

// The protocol's pattern for an account name (docs/protocol.md, section 2).
function validName(name) {
    return /^[A-Za-z0-9][A-Za-z0-9_-]{0,31}$/.test(name);
}

// Names the File Manager refuses for a new source: any that starts with OneDrive (seen on the Q10: "OneDrive",
// "OneDrive-TD"; "MSOneDriveNEW" mounted), and Dropbox and Box on suspicion. The engine refuses them too
// (engine.go reservedName).
function reservedName(name) {
    var n = String(name).toLowerCase();
    return n.indexOf("onedrive") == 0 || n.indexOf("dropbox") == 0 || n.indexOf("box") == 0;
}
