
const Base = {
    Debounce(func, wait) {
        let timeout;
        return function (...args) {
            clearTimeout(timeout);
            timeout = setTimeout(() => {
                func.apply(this, args);
            }, wait);
        };
    },
    Alert(message,type){
        const alertPlaceholder = document.getElementById('payloadAlertInfo');
        alertPlaceholder.innerHTML = `<div class="alert alert-${type} alert-dismissible" id="my-alert" role="alert">
          <div>${message}</div>
          <button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="${uiT('close')}"></button>
          </div>`;
    },
    CheckEmail(email){
        const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
        return emailRegex.test(email);
    },
    MaskString(str, start=3, end=4, mask = '*') {
        const startPart = _.take(str.split(''), start).join('');
        const endPart = _.takeRight(str.split(''), end).join('');
        const middleLength = (str.length - start - end) > 4 ? 4 :str.length-start-end;
        const masked = _.repeat(mask, middleLength);
        return startPart + masked + endPart;
    },
    FormatRelativeTime(pastTime){
        const now = new Date();
        const past = new Date(pastTime);
        const diffMs = now - past;

        const seconds = Math.floor(diffMs / 1000);
        const minutes = Math.floor(seconds / 60);
        const hours = Math.floor(minutes / 60);
        const days = Math.floor(hours / 24);
        const weeks = Math.floor(days / 7);

        if (!Number.isFinite(diffMs)) return pastTime;
        if (diffMs < 0) return uiT("labels.futureTime");
        const relative = new Intl.RelativeTimeFormat(uiLocale(), {numeric: "always"});
        if (seconds < 60) return relative.format(-seconds, "second");
        if (minutes < 60) return relative.format(-minutes, "minute");
        if (hours < 24) return relative.format(-hours, "hour");
        if (days < 7) return relative.format(-days, "day");
        if (weeks < 4) return relative.format(-weeks, "week");
        return past.toLocaleDateString(uiLocale(), {year: "numeric", month: "2-digit", day: "2-digit"});
    }
}

const Storage = {
    SetItem(key,val){
        return localStorage.setItem(key,val);
    },
    GetItem(key){
        return localStorage.getItem(key);
    },
    Clear(){
        const locale = savedUILocale();
        localStorage.clear();
        localStorage.setItem("i18n", locale);
    }
}

function ByteConvert(bytes, decimals = 2) {
    if (!+bytes) return `0 ${uiT("labels.bytes")}`;

    const k = 1024;
    const dm = decimals < 0 ? 0 : decimals;
    const sizes = [uiT("labels.bytes"), 'KB', 'MB', 'GB', 'TB', 'PB', 'EB', 'ZB', 'YB'];

    const i = Math.floor(Math.log(bytes) / Math.log(k));

    return `${((bytes / Math.pow(k, i)).toFixed(dm))} ${sizes[i]}`;
}


function LoadScript(src) {
    return new Promise((resolve, reject) => {
        const script = document.createElement('script');
        script.src = src;
        script.async = true;

        script.onload = resolve;
        script.onerror = reject;

        document.head.appendChild(script);
    })
}