const {test} = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const root = path.resolve(__dirname, '..');
const read = file => fs.readFileSync(path.join(root, file), 'utf8');
const locales = ['en', 'ja', 'zh'];
const messages = Object.fromEntries(locales.map(locale => [locale, JSON.parse(read(`ui/static/locales/${locale}.json`))]));
function flatten(object, prefix = '') {
    return Object.fromEntries(Object.entries(object).flatMap(([key, value]) => typeof value === 'object'
        ? Object.entries(flatten(value, `${prefix}${key}.`)) : [[prefix + key, value]]));
}
const catalogs = Object.fromEntries(locales.map(locale => [locale, flatten(messages[locale])]));
function walk(directory) {
    return fs.readdirSync(path.join(root, directory), {withFileTypes: true}).flatMap(entry => entry.isDirectory()
        ? walk(path.join(directory, entry.name)) : [path.join(directory, entry.name)]);
}
const components = [...walk('ui/src'), ...walk('ui/static/components')].filter(file => file.endsWith('.vue'));
const scripts = ['ui/index.js', 'ui/static/base.js', 'ui/static/i18n.js', ...walk('ui/static/apis')];

function runtime(savedLocale = 'en') {
    const diagnostics = [];
    const storage = new Map([['i18n', savedLocale]]);
    const context = vm.createContext({Intl, URL, Date, setTimeout, clearTimeout, console: {
        info() {}, log() {}, warn: (...args) => diagnostics.push(args.join(' ')), error: (...args) => diagnostics.push(args.join(' '))
    }});
    // Load the bundled browser libraries in their DOM-free mode.
    for (const file of ['ui/static/vue3.5.13.js', 'ui/static/vue-i18n.global.min.js']) vm.runInContext(read(file), context, {filename: file});
    context.window = context;
    context.document = {documentElement: {}, title: ''};
    context.localStorage = {getItem: key => storage.get(key) ?? null, setItem: (key, value) => storage.set(key, String(value)), clear: () => storage.clear()};
    context.uiURL = resource => new URL(resource, 'https://example.test/monitor/');
    const requests = [];
    context.fetch = async (url, options) => {
        requests.push({url: String(url), options});
        const locale = String(url).match(/\/static\/locales\/(en|ja|zh)\.json$/)?.[1];
        assert(locale, `Unexpected catalog request: ${url}`);
        return {ok: true, json: async () => messages[locale]};
    };
    for (const file of ['ui/static/i18n.js', 'ui/static/base.js', 'ui/static/navs/navs.js']) vm.runInContext(read(file), context, {filename: file});
    return {context, diagnostics, storage, requests};
}

function templateOf(source) {
    const head = source.split(/<script\b|<style\b/i)[0];
    return head.slice(head.indexOf('<template>') + '<template>'.length, head.lastIndexOf('</template>'));
}
function scriptOf(source) {
    return source.match(/<script\b[^>]*>([\s\S]*?)<\/script\b[^>]*>/i)?.[1];
}
function templateForTextChecks(source) {
    // Keep source tokens separate when omitting comments and interpolations.
    return templateOf(source).replace(/<!--[\s\S]*?-->/g, '\n').replace(/\{\{[\s\S]*?}}/g, '\n');
}
function decodeEntities(value) {
    const named = {amp: '&', lt: '<', gt: '>', quot: '"', apos: "'", nbsp: '\u00a0', middot: '·', laquo: '«', raquo: '»'};
    return value.replace(/&([a-z]+|#\d+|#x[\da-f]+);/gi, (entity, name) => {
        if (name[0] !== '#') {
            assert(name in named, `Unsupported entity in template: ${entity}`);
            return named[name];
        }
        return String.fromCodePoint(name.startsWith('#x') ? parseInt(name.slice(2), 16) : parseInt(name.slice(1), 10));
    });
}

test('component inspection matches script tag case and preserves source token boundaries', () => {
    assert.equal(scriptOf('<SCRIPT setup>const value = 1;</ScRiPt >'), 'const value = 1;');
    assert.equal(scriptOf('<script>const value = 1;</script\t\n bar>'), 'const value = 1;');
    assert.equal(templateOf('<template><p>content</p></template><SCRIPT>const value = 1;</SCRIPT>'), '<p>content</p>');
    assert.equal(templateForTextChecks('<template><!<!-- ignored -->--></template>'), '<!\n-->');
    assert.equal(templateForTextChecks('<template><{{ value }}!--</template>'), '<\n!--');
});

test('every language has nonempty messages with matching interpolation parameters', async () => {
    const {context, diagnostics} = runtime();
    const i18n = await context.createUII18n();
    i18n.global.fallbackLocale.value = false;
    const parameters = text => Array.from(text.matchAll(/\{(\w+)\}/g), match => match[1]).sort();
    for (const locale of locales) {
        assert.deepEqual(Object.keys(catalogs[locale]).sort(), Object.keys(catalogs.en).sort());
        i18n.global.locale.value = locale;
        for (const [key, text] of Object.entries(catalogs[locale])) {
            assert(text.trim(), `${locale}.${key} is empty`);
            const names = parameters(text);
            assert.deepEqual(names, parameters(catalogs.en[key]), `${locale}.${key} has different parameters`);
            const values = Object.fromEntries(names.map(name => [name, 'VALUE']));
            assert.equal(i18n.global.t(key, values), text.replace(/\{\w+\}/g, 'VALUE'), `${locale}.${key} did not resolve`);
        }
    }
    await context.Vue.nextTick();
    assert.deepEqual(diagnostics, []);
});

test('all component, navigation, chart, field and error references exist', () => {
    for (const file of [...components, ...scripts]) {
        for (const key of read(file).match(/\b(?:ui|labels|errors)\.[\w]+/g) || []) assert(key in catalogs.en, `${file}: missing ${key}`);
        for (const match of read(file).matchAll(/(?:\$t|uiT|\.t)\(\s*['"]([^'"]+)['"]/g)) assert(match[1] in catalogs.en, `${file}: missing ${match[1]}`);
    }
    const {context} = runtime();
    const inspect = nodes => {
        for (const node of nodes) {
            assert(node.mark in catalogs.en, `Missing navigation translation: ${node.mark}`);
            inspect(node.children || []);
        }
    };
    inspect(vm.runInContext('Nav', context));
    for (const table of vm.runInContext('[UI_TEXT_KEYS, UI_FIELD_KEYS, UI_ERROR_KEYS]', context)) {
        for (const key of Object.values(table)) assert(key in catalogs.en, `Missing display translation: ${key}`);
    }
});

test('all Vue templates compile and component scripts have valid syntax', () => {
    const {context, diagnostics} = runtime();
    context.decodeEntities = decodeEntities;
    for (const file of components) {
        const source = read(file);
        context.template = templateOf(source);
        vm.runInContext('Vue.compile(template, {decodeEntities})', context, {filename: file});
        const script = scriptOf(source);
        if (script) new vm.Script(script.replace(/^import\s+.*?;?\s*$/gm, '').replace(/export default /, 'const component = '), {filename: file});
    }
    for (const file of scripts) new vm.Script(read(file), {filename: file});
    assert.deepEqual(diagnostics, []);
});

test('templates contain no untranslated text or static accessibility labels', () => {
    const allowedText = new Set(['BeanQ', 'Mongo', 'SSL', 'Redis', 'Google', 'Slack', 'Retail AI Inc', 'SMTP', 'SendGrid']);
    for (const file of components) {
        const template = templateForTextChecks(read(file));
        const tags = /<(?:[^>"']|"[^"]*"|'[^']*')*>/g;
        const chunks = template.replace(tags, '\n').replace(/&[^;]+;/g, '').split('\n').map(text => text.trim()).filter(text => /[a-z\u3040-\u30ff\u4e00-\u9fff]/i.test(text));
        for (const text of chunks) assert(allowedText.has(text), `${file}: hardcoded text ${JSON.stringify(text)}`);
        for (const match of template.matchAll(/(?<![\w:@#-])(placeholder|title|aria-label|alt|data-bs-title)\s*=\s*(["'])(.*?)\2/g)) {
            assert(!/[a-z]/i.test(match[3]) || ['/path/to/ca.pem', 'tenant-xxxxx-trial'].includes(match[3]), `${file}: untranslated ${match[1]}=${JSON.stringify(match[3])}`);
        }
    }
});

test('saved language is applied before sign-in, persists across logout, and updates document metadata', async () => {
    for (const saved of ['en', 'ja', 'zh', 'invalid']) {
        const {context, storage, requests, diagnostics} = runtime(saved);
        const i18n = await context.createUII18n();
        assert.equal(i18n.global.locale.value, saved === 'invalid' ? 'en' : saved);
        assert.equal(requests.length, 3);
        for (const request of requests) assert(request.url.startsWith('https://example.test/monitor/static/locales/'));
        context.setUILocale('zh');
        await context.Vue.nextTick();
        assert.equal(context.document.documentElement.lang, 'zh-CN');
        assert.equal(context.document.title, catalogs.zh['ui.appTitle']);
        storage.set('authenticated', '1');
        vm.runInContext('Storage.Clear()', context);
        assert.equal(storage.get('i18n'), 'zh');
        assert.equal(storage.has('authenticated'), false);
        context.setUILocale('invalid');
        assert.equal(i18n.global.locale.value, 'zh');
        assert.deepEqual(diagnostics, []);
    }
});

test('status labels, errors, units and relative times follow language without changing payload data', async () => {
    const {context, diagnostics} = runtime();
    await context.createUII18n();
    for (const locale of locales) {
        context.setUILocale(locale);
        assert.equal(context.uiText('Run'), catalogs[locale]['labels.running']);
        assert.equal(context.uiText('normal_stream'), catalogs[locale]['ui.normal']);
        assert.equal(context.uiText('sequence_queue'), catalogs[locale]['ui.sequential']);
        assert.equal(context.uiText('compensate'), catalogs[locale]['labels.compensate']);
        assert.equal(context.uiText('prepare'), catalogs[locale]['ui.prepared']);
        assert.equal(context.uiText('customer-created-topic'), 'customer-created-topic');
        assert.equal(context.uiField('Message Id'), catalogs[locale]['ui.messageID']);
        assert.equal(context.uiField('_id'), catalogs[locale]['labels.objectId']);
        assert.equal(context.uiField('pendingRetry'), catalogs[locale]['labels.pendingRetries']);
        assert.equal(context.uiField('customerField'), 'customerField');
        assert.equal(context.uiError({response: {status: 401}}), catalogs[locale]['ui.yourLoginSessionHasExpired']);
        assert.equal(context.uiError({response: {data: {msg: 'Incorrect username or password'}}}), catalogs[locale]['errors.credentials']);
        assert.equal(context.uiError({code: 'ERR_NETWORK'}), catalogs[locale]['errors.network']);
        assert.equal(context.uiError('errors.requiredCredentials'), catalogs[locale]['errors.requiredCredentials']);
        assert.equal(vm.runInContext('ByteConvert(0)', context), `0 ${catalogs[locale]['labels.bytes']}`);
        context.past = new Date(Date.now() - 120000).toISOString();
        const relative = vm.runInContext('Base.FormatRelativeTime(past)', context);
        assert.equal(relative, new Intl.RelativeTimeFormat(locale, {numeric: 'always'}).format(-2, 'minute'));
    }
    await context.Vue.nextTick();
    assert.deepEqual(diagnostics, []);
});

test('dashboard metric captions switch languages and missing latency values stay readable', async () => {
    const {context, diagnostics} = runtime();
    await context.createUII18n();
    const source = read('ui/src/pages/home.vue');
    const start = source.indexOf('const advancedMetricCards = computed(');
    const end = source.indexOf('const filteredQueueRows', start);
    vm.runInContext(`
        const computed = Vue.computed;
        const advancedMetrics = Vue.ref({e2eLatencyP50Sec: null, e2eLatencyP95Sec: null, e2eLatencyP99Sec: null});
        const formatNum = String;
        ${source.slice(start, end)}
        window.metricCards = advancedMetricCards;
    `, context);
    for (const locale of locales) {
        context.setUILocale(locale);
        assert.equal(context.metricCards.value[1].sub, catalogs[locale]['labels.lastAck']);
        assert.equal(context.metricCards.value[0].sub, 'P50 — · P95 —');
    }
    await context.Vue.nextTick();
    assert.deepEqual(diagnostics, []);
});

test('settings controls have their own labels rather than labels from other sections', () => {
    const controls = new Set();
    for (const file of walk('ui/src/pages/setting/config').filter(file => file.endsWith('.vue'))) {
        const template = templateOf(read(file));
        const localIds = Array.from(template.matchAll(/<(?:input|select|textarea)\b[^>]*?\sid="([^"]+)"/g), match => match[1]);
        for (const id of localIds) {
            assert(!controls.has(id), `Duplicate settings control: ${id}`);
            controls.add(id);
        }
        for (const match of template.matchAll(/<label\s+for="([^"]+)"/g)) {
            assert(localIds.includes(match[1]), `${file}: label points outside its section: ${match[1]}`);
        }
    }
});

test('dashboard resizes both charts once after layout updates', async () => {
    const {context} = runtime();
    const resized = [];
    context.nextTick = context.Vue.nextTick;
    context.line1 = {value: {resize: () => resized.push('trend')}};
    context.latencyChart = {value: {resize: () => resized.push('latency')}};
    const source = read('ui/src/pages/home.vue');
    const start = source.indexOf('function resize() {');
    const end = source.indexOf('\nwatch(', start);
    vm.runInContext(`let resizePending = false; ${source.slice(start, end)}`, context);
    context.resize();
    context.resize();
    assert.deepEqual(resized, []);
    await context.Vue.nextTick();
    assert.deepEqual(resized, ['trend', 'latency']);
    context.line1.value = null;
    context.latencyChart.value = null;
    context.resize();
    await context.Vue.nextTick();
    assert.deepEqual(resized, ['trend', 'latency']);
});

test('settings tab selection supports mouse and keyboard navigation', async () => {
    const {context} = runtime();
    const source = read('ui/src/pages/setting/config.vue');
    const start = source.indexOf('const sections = [');
    const end = source.indexOf('\nimport ', start);
    vm.runInContext(`const ref = Vue.ref; const nextTick = Vue.nextTick; ${source.slice(start, end)}`, context);
    assert.equal(vm.runInContext('activeSection.value', context), 'google');
    await context.selectSection(4);
    assert.equal(vm.runInContext('activeSection.value', context), 'alert-rule');
    await context.selectSection(3);
    assert.equal(vm.runInContext('activeSection.value', context), 'slack');
    await context.selectSection(5);
    assert.equal(vm.runInContext('activeSection.value', context), 'google');
    await context.selectSection(-1);
    assert.equal(vm.runInContext('activeSection.value', context), 'alert-rule');
});
