const UI_LOCALES = ["en", "ja", "zh"];

function savedUILocale() {
    try {
        const saved = localStorage.getItem("i18n");
        if (UI_LOCALES.includes(saved)) return saved;
    } catch {}
    return "en";
}

async function createUII18n() {
    const entries = await Promise.all(UI_LOCALES.map(async locale => {
        const response = await fetch(uiURL(`static/locales/${locale}.json`), {cache: "no-cache", credentials: "same-origin"});
        if (!response.ok) throw new Error(`Unable to load locale: ${locale}`);
        return [locale, await response.json()];
    }));
    const i18n = VueI18n.createI18n({legacy: false, locale: savedUILocale(), fallbackLocale: "en", messages: Object.fromEntries(entries)});
    window.BeanqI18n = i18n;
    Vue.watch(i18n.global.locale, locale => {
        document.documentElement.lang = locale === "zh" ? "zh-CN" : locale;
        document.title = i18n.global.t("ui.appTitle");
    }, {immediate: true});
    return i18n;
}

function uiT(key, values) {
    return window.BeanqI18n.global.t(key, values || {});
}

function uiLocale() {
    return window.BeanqI18n?.global.locale.value || savedUILocale();
}

function setUILocale(locale) {
    if (!UI_LOCALES.includes(locale)) return;
    window.BeanqI18n.global.locale.value = locale;
    try { localStorage.setItem("i18n", locale); } catch {}
}

// Only translate application-owned enumerations. Identifiers and payloads stay verbatim.
function uiText(value) {
    const key = UI_TEXT_KEYS[String(value ?? "").toLowerCase()];
    return key ? uiT(key) : value;
}

const UI_TEXT_KEYS = {
    "all": "labels.all", "normal": "ui.normal", "delay": "ui.delay", "sequence": "ui.sequential", "sequence_queue": "ui.sequential", "sequential": "ui.sequential",
    "normal_stream": "ui.normal", "delay_stream": "ui.delay", "sequence_stream": "ui.sequential", "sequential_stream": "ui.sequential",
    "run": "labels.running", "running": "labels.running", "stop": "labels.stopped", "stopped": "labels.stopped",
    "prepare": "ui.prepared", "received": "labels.received", "dead_letter": "ui.deadLetters",
    "logic": "labels.messageLog", "opt": "operationLog", "action": "labels.execute", "compensate": "labels.compensate",
    "info": "info", "error": "ui.error",
    "published": "ui.published", "success": "success", "succeeded": "success", "succeed": "success", "fail": "fail", "failed": "fail",
    "prepared": "ui.prepared", "aborting": "ui.aborting", "aborted": "labels.aborted", "pending": "ui.pending", "processing": "labels.processing",
    "dlq": "ui.deadLetters", "system": "labels.systemError", "slack": "labels.slack", "email": "ui.email",
    "a new dlq message is sent to the dlq topic.": "labels.dlqTrigger", "consumer message failed": "labels.failedTrigger", "beanq system error": "labels.systemError"
};

function uiError(error) {
    if (!error) return "";
    const message = typeof error === "string" ? error : error.response?.data?.msg || error.message || "";
    if (window.BeanqI18n?.global.te(message)) return uiT(message);
    const key = UI_ERROR_KEYS[message.trim().toLowerCase()];
    if (key) return uiT(key);
    if (typeof error === "string") return message;
    const status = error.response?.status || error.status;
    if (status === 401) return uiT("ui.yourLoginSessionHasExpired");
    if (status === 403) return uiT("errors.forbidden");
    if (status === 404) return uiT("errors.notFound");
    if (status === 429) return uiT("errors.tooManyAttempts");
    if (error.code === "ERR_NETWORK") return uiT("errors.network");
    if (error.code === "ECONNABORTED") return uiT("errors.timeout");
    return uiT("errors.requestFailed");
}

const UI_ERROR_KEYS = {
    "screen is locked": "screenLocked", "success": "success", "missing id": "errors.missingId", "missing name": "ui.pleaseInputARoleName", "missing parameter": "errors.missingParameter",
    "incorrect username or password": "errors.credentials", "account and password are required": "errors.requiredCredentials", "username or password are required": "errors.requiredCredentials",
    "verification failed, please try again": "errors.verification", "verification error, please try again": "errors.verification",
    "google cloud fraud defense is not loaded": "errors.verificationUnavailable", "login failed": "errors.loginFailed",
    "unauthorized": "errors.forbidden", "no permission": "errors.forbidden", "incorrect password": "lockIncorrectPassword", "unable to verify password": "lockVerificationFailed",
    "unable to sign out. please try again.": "errors.logoutFailed", "account is disabled or does not exist": "errors.inactiveAccount",
    "role is missing or invalid": "errors.invalidRole", "account name is reserved": "errors.reservedAccount", "user not found": "errors.notFound",
    "record not found": "errors.notFound", "event not found": "errors.notFound", "dead letter not found": "errors.notFound", "workflow not found": "errors.notFound",
    "too many authentication attempts; try again later": "errors.tooManyAttempts", "network error": "errors.network",
    "session expired or revoked": "ui.yourLoginSessionHasExpired", "session expired or permission revoked": "ui.yourLoginSessionHasExpired",
    "type is error": "errors.invalidType", "prevent multiple retries": "errors.duplicateRetry", "invalid oauth state": "errors.oauthState",
    "mongo is not configured": "errors.mongoUnavailable", "workflow storage is not configured": "errors.workflowUnavailable",
    "key is outside the configured prefix": "errors.keyPrefix", "redis inspection exceeds the scan budget": "errors.scanBudget",
    "request body must not exceed 1 mib": "errors.bodyLimit", "duration must be between 1s and 24h": "errors.duration",
    "password must contain between 12 and 72 bytes.": "ui.passwordMustContainBetween12And72Bytes"
};
for (const message of [
    "internal server error", "unable to complete storage operation", "unable to load stream data", "unable to load dashboard data",
    "unable to revoke session", "unable to verify permissions", "unable to verify account", "unable to verify google account",
    "unable to load login configuration", "invalid configured google callback url", "authentication storage is unavailable",
    "authorization storage is unavailable", "session storage is unavailable", "event storage is unavailable"
]) UI_ERROR_KEYS[message] = "errors.serviceUnavailable";

function uiField(field) {
    if (field === "_id") return uiT("labels.objectId");
    const normalized = String(field).replace(/[\s_-]/g, "").toLowerCase();
    const key = UI_FIELD_KEYS[normalized];
    return key ? uiT(key) : field;
}
const UI_FIELD_KEYS = {
    "objectid": "labels.objectId", "id": "ui.messageID", "messageid": "ui.messageID", "maxlen": "labels.maxLength", "maxlength": "labels.maxLength",
    "logtype": "labels.logType", "moodtype": "ui.moodType", "channel": "channel", "topic": "ui.topic", "payload": "ui.payload",
    "addtime": "ui.addTime", "executetime": "labels.executeTime", "priority": "ui.priority", "retry": "labels.messageRetry",
    "deadletterretry": "labels.deadLetterRetry", "timetorun": "labels.timeToRun", "runtime": "ui.runtime", "status": "ui.status",
    "begintime": "labels.beginTime", "endtime": "labels.endTime", "pendingretry": "labels.pendingRetries",
    "consumer": "labels.consumer", "key": "labels.queueKey"
};
