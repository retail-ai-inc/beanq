// Browser privacy lock. Authentication remains enforced by the server Cookie.
const IdleLock = (() => {
    const timeout = 10 * 60 * 1000;
    const key = "beanq:idle-lock:" + (window.BEANQ_BASE_URL || window.location.pathname);
    const listeners = new Set();
    const events = ["pointerdown", "pointermove", "keydown", "scroll", "touchstart"];
    let state = {lastActivity: Date.now(), locked: false};
    let running = false;
    let timer = null;
    let lastWrite = 0;
    const channel = typeof BroadcastChannel === "function" ? new BroadcastChannel(key) : null;

    function read() {
        try {
            const value = JSON.parse(localStorage.getItem(key));
            if (value && Number.isFinite(value.lastActivity) && typeof value.locked === "boolean") {
                state = value;
            }
        } catch (_) {}
    }
    function notify() {
        listeners.forEach(listener => listener(state.locked));
    }
    function save() {
        try { localStorage.setItem(key, JSON.stringify(state)); } catch (_) {}
        channel?.postMessage(state);
    }
    function check() {
        if (!running) return false;
        const previous = state.locked;
        read();
        if (!state.locked && Date.now() - state.lastActivity >= timeout) {
            state.locked = true;
            save();
        }
        if (previous !== state.locked) notify();
        return state.locked;
    }
    function activity(event) {
        if (event.isTrusted === false || document.visibilityState === "hidden") return;
        if (check()) return; // Check before updating: waking a sleeping tab cannot unlock it.
        const now = Date.now();
        if (now - lastWrite < 1000) return;
        state.lastActivity = now;
        lastWrite = now;
        save();
    }
    function sync(event) {
        if (event && event.key !== undefined && event.key !== key) return;
        check();
    }
    window.addEventListener("storage", sync);
    if (channel) channel.onmessage = event => {
        // Also works when storage is unavailable.
        if (event.data && Number.isFinite(event.data.lastActivity) && typeof event.data.locked === "boolean") {
            state = event.data;
            if (running) {
                check();
                notify();
            }
        }
    };
    return {
        Start() {
            if (running) { check(); return; }
            read();
            running = true;
            check();
            save();
            events.forEach(event => window.addEventListener(event, activity, {capture: true, passive: true}));
            window.addEventListener("focus", sync);
            document.addEventListener("visibilitychange", sync);
            timer = setInterval(check, 1000);
        },
        Stop() {
            running = false;
            clearInterval(timer);
            events.forEach(event => window.removeEventListener(event, activity, true));
            window.removeEventListener("focus", sync);
            document.removeEventListener("visibilitychange", sync);
        },
        Check: check,
        IsLocked() { return running && check(); },
        Subscribe(listener) {
            listeners.add(listener);
            listener(this.IsLocked());
            return () => listeners.delete(listener);
        },
        Reset() {
            // Called only after a successful login or password check.
            state = {lastActivity: Date.now(), locked: false};
            lastWrite = 0;
            save();
            notify();
        }
    };
})();
