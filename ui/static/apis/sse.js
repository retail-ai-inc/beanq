const sseApi = {
    // Own the connection and pending retry for one component subscription.
    CreateScope(){
        let source = null;
        let retryTimer = null;
        let stopped = false;
        const close = () => {
            if (retryTimer !== null) clearTimeout(retryTimer);
            retryTimer = null;
            if (source) {
                source.onopen = null;
                source.onerror = null;
                source.close();
                source = null;
            }
        };
        return {
            Connect(url, {event, onEvent, onError, onOpen}){
                if (stopped || (typeof IdleLock !== "undefined" && IdleLock.IsLocked())) return null;
                close();
                const current = sseApi.Init(url);
                source = current;
                const active = () => !stopped && source === current;
                current.onopen = (e) => { if (active()) onOpen?.(e); };
                current.onerror = (e) => { if (active()) onError?.(e); };
                current.addEventListener(event, (e) => { if (active()) onEvent(e); });
                return current;
            },
            Retry(callback, delay){
                if (stopped || (typeof IdleLock !== "undefined" && IdleLock.IsLocked())) return;
                close();
                retryTimer = setTimeout(() => {
                    retryTimer = null;
                    if (!stopped) callback();
                }, delay);
            },
            Close: close,
            Stop(){
                stopped = true;
                close();
            }
        };
    },
    Init(url){
		if (typeof url !== "string" || url.trim() === "") {
			throw new TypeError("SSE URL must be a non-empty string");
		}
		return new EventSource(uiURL(`api/v1/${url}`).href, {withCredentials:true});
    }
}

if (typeof module !== "undefined" && module.exports) {
	module.exports = sseApi;
}
