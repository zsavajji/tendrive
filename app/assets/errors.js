// The text of a failed request, by the engine's error code (docs/protocol.md, section 6). Not a library
// (no .pragma): qsTr needs the importing document.
function errorText(code, message) {
    switch (code) {
    case "disconnected":
        return qsTr("The engine is not connected. Try again in a moment.")
    case "cancelled":
        return qsTr("Cancelled.")
    case "timeout":
        return qsTr("The sign-in took too long.")
    case "busy":
        return qsTr("Another sign-in is going on. Finish it first.")
    case "exists":
        return qsTr("An account with that name already exists.")
    case "bad_name":
        return qsTr("That name is not allowed. Use letters, digits, - and _, up to 32.")
    case "no_port":
        return qsTr("There are already 32 accounts.")
    case "not_found":
        return qsTr("That account or folder was not found.")
    case "io":
        return qsTr("A file could not be read.")
    case "bad_request":
        return qsTr("The engine did not accept the request.")
    case "locked":
        return qsTr("Tendrive is locked. Unlock it first.")
    case "disabled":
        return qsTr("Tendrive is off. Turn it on in the app.")
    case "no_key":
        return qsTr("This service needs your own key. Add it in Settings, OAuth keys.")
    case "bad_passphrase":
        return qsTr("Wrong passphrase")
    case "rclone":
        return qsTr("The service refused: %1").arg(message)
    }
    return qsTr("That did not work: %1").arg(message)
}

// What to do about a failed sign-in (remote.create, remote.answer, remote.signin), from rclone's or the
// provider's text; "" when nothing matches. The order matters: the specific texts first.
function signinHint(code, message) {
    var m = message || ""
    function has(text) {
        return m.indexOf(text) >= 0
    }
    if (has("AADSTS7000215")) {
        return qsTr("The client secret is wrong. In Microsoft Entra use the secret's Value, not its Secret ID (make a new secret if the Value is no longer shown).")
    }
    if (has("AADSTS700025")) {
        return qsTr("The app is a public (desktop) client. Clear the key in Settings and enter only the Client ID.")
    }
    if (has("AADSTS70000") || has("code has expired")) {
        return qsTr("The sign-in took too long. Try again and finish it within a few minutes.")
    }
    if (has("userAudience") || has("not enabled for consumers") || has("AADSTS50020")) {
        return qsTr("In Microsoft Entra the app must accept \"Accounts in any organizational directory and personal Microsoft accounts\" (signInAudience AzureADandPersonalMicrosoftAccount, requestedAccessTokenVersion 2).")
    }
    if (has("redirect_uri_mismatch") || has("AADSTS50011")) {
        return qsTr("The redirect URL registered with the provider must be exactly the one shown in Settings, OAuth keys.")
    }
    if (has("invalid_client")) {
        return qsTr("The client ID or secret in Settings, OAuth keys is wrong for this provider.")
    }
    if (has("access_denied")) {
        return qsTr("Access was declined in the browser.")
    }
    if (code == "timeout") {
        return qsTr("There was no sign-in within 10 minutes.")
    }
    return ""
}

// An account's state, on one line: its second line in the list.
function stateText(remote, master) {
    if (!master || !remote.enabled) {
        return qsTr("Off")
    }
    if (remote.serving) {
        return qsTr("On")
    }
    if (remote.error != "") {
        return qsTr("Not available: %1").arg(remote.error)
    }
    return qsTr("Starting")
}

// An upload's state, on one line.
function uploadText(upload) {
    switch (upload.state) {
    case "queued":
        return qsTr("Waiting")
    case "running":
        if (upload.size > 0) {
            return qsTr("Sending, %1%").arg(Math.floor(100 * upload.bytes / upload.size))
        }
        return qsTr("Sending")
    case "done":
        return qsTr("Sent")
    case "cancelled":
        return qsTr("Cancelled")
    }
    return qsTr("Failed: %1").arg(upload.error)
}

// A size in bytes, for people: "512 B", "1.5 GB" (units as the phone's File Manager writes them, not translated).
// "2026-12-08T10:00:00Z" (UTC, the engine's) as the phone's local "2026-12-08 11:00". By hand: Date.parse of ISO
// strings is not reliable in Qt 4.8's script engine, and Qt.DefaultLocaleShortDate is not there in Cascades (the
// date came out empty, and the label with it).
function timeText(text) {
    var m = /^(\d+)-(\d+)-(\d+)T(\d+):(\d+):(\d+)/.exec(text);
    if (!m) {
        return text;
    }
    var d = new Date(Date.UTC(parseInt(m[1], 10), parseInt(m[2], 10) - 1, parseInt(m[3], 10),
        parseInt(m[4], 10), parseInt(m[5], 10), parseInt(m[6], 10)));
    var two = function (n) {
        return n < 10 ? "0" + n : String(n);
    };
    return d.getFullYear() + "-" + two(d.getMonth() + 1) + "-" + two(d.getDate()) + " " + two(d.getHours()) + ":" + two(d.getMinutes());
}

function sizeText(bytes) {
    var units = ["B", "KB", "MB", "GB", "TB"];
    var n = bytes;
    var i = 0;
    while (n >= 1024 && i < units.length - 1) {
        n = n / 1024;
        i++;
    }
    return (i == 0 ? String(Math.round(n)) : n.toFixed(1)) + " " + units[i];
}
