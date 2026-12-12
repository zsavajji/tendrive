.pragma library
// What the pages share: the engine link (given once by the root page), the accounts and uploads as the
// engine last said them, the replies waiting for their command, and the pages' subscriptions. A library:
// one copy for every page. It holds no text for the user (lupdate cannot read a library, and qsTr needs a
// document): the words are in errors.js and services.js.

var link = null;
var remotes = [];
var uploads = [];
// locked: the engine has a passphrase and has not been given it; it then lists no accounts, and the sources
// of the File Manager must not be synced from that empty list. mode: "device" or "passphrase" (a vault event).
var info = { version: "", rclone: "", memMB: 0, secret: "", locked: false, mode: "" };
// What the root page lets the others do: open(kind, props, replaceSignin), step(ok, result, code, message,
// name), home(), pop(), say(text), resolve(accountName, path), askDeletes(accountName, pin).
var ops = {};

var pending = {};   // request id -> function(ok, result, code, message)
var listeners = {}; // topic -> { token: function }
var lastToken = 0;

function init(engineLink) {
    link = engineLink;
    link.reply.connect(onReply);
    link.event.connect(onEvent);
}

// A subscription to "status", "remotes", "upload", "signin", "vault" or "cache" ({name, bytes} of source.cacheMeasured, -1 = unknown). Returns the token for off().
function on(topic, fn) {
    if (!listeners[topic]) {
        listeners[topic] = {};
    }
    lastToken++;
    listeners[topic][lastToken] = fn;
    return { topic: topic, id: lastToken };
}

function off(token) {
    if (token && listeners[token.topic]) {
        delete listeners[token.topic][token.id];
    }
}

function emit(topic, arg) {
    var all = listeners[topic];
    if (!all) {
        return;
    }
    var fns = [];
    for (var id in all) {
        fns.push(all[id]);
    }
    for (var i = 0; i < fns.length; i++) {
        fns[i](arg);
    }
}

// Sends a command ({cmd: ..., fields}); fn(ok, result, errorCode, errorMessage) is called once when its reply
// arrives, in whatever order the replies come. Not connected: fn is called at once with "disconnected".
function call(command, fn) {
    var id = link.send(command);
    if (id == "") {
        if (fn) {
            fn(false, null, "disconnected", "");
        }
        return "";
    }
    if (fn) {
        pending[id] = fn;
    }
    return id;
}

function onReply(id, ok, result, errorCode, errorMessage) {
    var fn = pending[id];
    if (fn) {
        delete pending[id];
        fn(ok, result, errorCode, errorMessage);
    }
}

function onEvent(name, data) {
    if (name == "status") {
        info = { version: data.version, rclone: data.rclone, memMB: data.memMB, secret: data.secret,
            locked: data.locked === true, mode: info.mode };
        remotes = data.remotes ? data.remotes : [];
        uploads = data.uploads ? data.uploads : [];
        emit("status", data);
        emit("remotes", remotes);
    } else if (name == "remotes") {
        remotes = data.remotes ? data.remotes : [];
        emit("remotes", remotes);
    } else if (name == "upload") {
        var found = false;
        for (var i = 0; i < uploads.length; i++) {
            if (uploads[i].id == data.id) {
                uploads[i] = data;
                found = true;
            }
        }
        if (!found) {
            uploads.push(data);
        }
        emit("upload", data);
    } else if (name == "signin") {
        emit("signin", data);
    } else if (name == "vault") {
        // Only the state: the engine sends the account list (a remotes event) right after an unlock, and
        // a refill from the empty list before it would remove the File Manager's sources.
        info.locked = data.locked === true;
        info.mode = data.mode;
        emit("vault", data);
    }
}

// The engine's answer to remote.set: one account, as it is now.
function applyRemote(remote) {
    for (var i = 0; i < remotes.length; i++) {
        if (remotes[i].name == remote.name) {
            remotes[i] = remote;
        }
    }
    emit("remotes", remotes);
}

function remoteByName(name) {
    for (var i = 0; i < remotes.length; i++) {
        if (remotes[i].name == name) {
            return remotes[i];
        }
    }
    return null;
}

function names() {
    var all = [];
    for (var i = 0; i < remotes.length; i++) {
        all.push(remotes[i].name);
    }
    return all;
}
