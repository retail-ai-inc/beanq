<template>
  <main class="login-page">
    <div class="login-shell">
      <aside class="login-brand" :aria-label="$t('ui.aboutTheMonitoringConsole')">
        <div class="brand-heading">
          <span class="brand-mark" aria-hidden="true">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
              <rect x="3" y="4" width="18" height="14" rx="3"/>
              <path d="M8 21h8M12 18v3M7 13V9m5 4V7m5 6v-3"/>
            </svg>
          </span>
          <span>{{ title === 'Welcome To BeanQ Monitor' ? $t('labels.welcomeTitle') : title }}</span>
        </div>
        <div class="brand-content">
          <span class="brand-eyebrow">{{ $t('labels.monitoringOperations') }}</span>
          <h2>{{ $t('labels.queueMonitoringOperations') }}</h2>
          <p>{{ $t('ui.trackQueueActivityInspectMessageLogsAndManageYour') }}</p>
          <ul class="brand-features">
            <li><span class="feature-number">01</span><span>{{ $t('ui.queueVisibility') }}</span></li>
            <li><span class="feature-number">02</span><span>{{ $t('ui.messageInsights') }}</span></li>
            <li><span class="feature-number">03</span><span>{{ $t('ui.infrastructureManagement') }}</span></li>
          </ul>
        </div>
        <div class="brand-footer">{{ $t('ui.beanqMonitoringConsole') }}</div>
      </aside>

      <section class="login-panel" aria-labelledby="login-title">
        <div class="login-card">
          <LanguageSelect />
          <header class="login-heading">
            <span class="login-eyebrow">{{ $t('ui.consoleAccess') }}</span>
            <h1 id="login-title">{{ $t('ui.welcomeBack') }}</h1>
            <p>{{ $t('ui.signInToYourMonitoringWorkspace') }}</p>
          </header>
          <div class="login-fields">
            <div class="login-field">
              <label for="login-username">{{ $t('ui.username') }}</label>
              <input class="form-control" type="text" :placeholder="$t('ui.username')" name="userName" autocomplete="off" id="login-username" :aria-label="$t('ui.username')" v-model="user.username">
            </div>
            <div class="login-field">
              <label for="login-password">{{ $t('lockPassword') }}</label>
              <input class="form-control" type="password" :placeholder="$t('lockPassword')" name="password" autocomplete="off" id="login-password" :aria-label="$t('lockPassword')" v-model="user.password">
            </div>
          </div>
          <div class="form-check remember-login">
            <input class="form-check-input" type="checkbox" v-model="expiredTimeBool" id="flexCheckDefault">
            <label class="form-check-label" for="flexCheckDefault">{{ $t('ui.keepMeSignedInFor30Days') }}</label>
          </div>
          <button class="btn btn-primary login-submit" type="button" :disabled="disabled" @click="onSubmit">

            <span v-if="disabled" class="spinner-border spinner-border-sm" role="status" aria-hidden="true"></span>
            <span v-if="disabled">{{ $t('ui.loading') }}</span>
            <span v-else>{{ $t('ui.login') }}</span>
          </button>
          <div id="errorMsg" class="login-error" role="alert" aria-live="polite">{{ $uiError(msg) }}</div>
          <button type="button" class="btn btn-outline-secondary google-login" @click="googleLogin" v-if="showGoogleLogin">
            <svg xmlns="http://www.w3.org/2000/svg" aria-hidden="true" width="16" height="16" fill="currentColor" class="bi bi-google" viewBox="0 0 16 16">
              <path d="M15.545 6.558a9.42 9.42 0 0 1 .139 1.626c0 2.434-.87 4.492-2.384 5.885h.002C11.978 15.292 10.158 16 8 16A8 8 0 1 1 8 0a7.689 7.689 0 0 1 5.352 2.082l-2.284 2.284A4.347 4.347 0 0 0 8 3.166c-2.087 0-3.86 1.408-4.492 3.304a4.792 4.792 0 0 0 0 3.063h.003c.635 1.893 2.405 3.301 4.492 3.301 1.078 0 2.004-.276 2.722-.764h-.003a3.702 3.702 0 0 0 1.599-2.431H8v-3.08h7.545z"/>
            </svg>
            <span>{{ $t('ui.signInWithGoogle') }}</span>
          </button>
        </div>
        <footer class="login-footer">BeanQ &middot; {{ $t('ui.queueMonitoring') }}</footer>
      </section>
    </div>
  </main>
</template>

<script setup>
import { ref,reactive,toRefs,onMounted,onUnmounted } from "vue";
import LanguageSelect from "../../static/components/languageSelect.vue";
import { useRouter } from 'vueRouter';

const LOGIN_ACTION = "LOGIN";

const [formData,useRe] = [
    reactive({
      user:{"username":"","password":""},
      title:config.title,
    }),
  useRouter()
];
const expiredTimeBool = ref(false);

const [disabled,msg] = [ref(false),ref("")];

function handleKeyDown(event){
  if(event.key === "Enter"){
    onSubmit(event)
  }
}

const getConfig = async ()=>{
  return await loginApi.AllowGoogle();
}

const showGoogleLogin = ref(false);
const allowGoogle = async (data)=>{
    showGoogleLogin.value = data?.enabled === true;
}

const googleReCaptcha = ref({
  active:false,
  siteKey:""
});
const googlereCAPTCHA = async(data)=>{
  const active = !!data?.active;
  const siteKey = data?.siteKey || "";
  googleReCaptcha.value = {active, siteKey};
  if(!active || siteKey === ""){
    return;
  }
  await LoadScript(`https://www.google.com/recaptcha/enterprise.js?render=${encodeURIComponent(siteKey)}`);
};

const debouncedHandleKeydown = Base.Debounce(handleKeyDown, 400);

onMounted(async ()=>{
	let {authenticated="", redirect=""} = useRe.currentRoute.value.query;
	rememberLoginRedirect(redirect);

	if (authenticated === "1"){
    try { await roleApi.RefreshSession(); } catch (error) {
      msg.value = error;
      return;
    }
    IdleLock.Reset();
    Storage.SetItem("authenticated","1");
    useRe.replace(takeLoginRedirect(redirect));
    return;
  }

  let {google,googleReCAPTCHA} = await getConfig();

  await allowGoogle(google);
  await googlereCAPTCHA(googleReCAPTCHA);

  window.addEventListener("keydown",debouncedHandleKeydown);

})

onUnmounted(()=>{
  window.removeEventListener("keydown",debouncedHandleKeydown)
})

function executeFraudDefense(siteKey){
  return new Promise((resolve, reject) => {
    if (!window.grecaptcha?.enterprise) {
      reject(new Error("errors.verificationUnavailable"));
      return;
    }
    grecaptcha.enterprise.ready(async () => {
      try {
        const token = await grecaptcha.enterprise.execute(siteKey, {action: LOGIN_ACTION});
        resolve(token);
      } catch (e) {
        reject(e);
      }
    });
  });
}

async function onSubmit(event){
  event.preventDefault();

  disabled.value = true;
  msg.value = "";
  let {username,password} = formData.user;

  if (username === "" || password === ""){
    msg.value = "errors.requiredCredentials";
    disabled.value = false;
    return;
  }

  let {siteKey,active} = googleReCaptcha.value;
  let recaptchaToken = "";

  if(active && siteKey !== ""){
    try{
      recaptchaToken = await executeFraudDefense(siteKey);
      if(!recaptchaToken){
        msg.value = "errors.verification";
        disabled.value = false;
        return;
      }
    }catch (e) {
      msg.value = "errors.verification";
      disabled.value = false;
      return;
    }
  }

  await login(username,password,expiredTimeBool.value, recaptchaToken);
}

async function login(username,password,expiredTimeBool, recaptchaToken){
  try{
    let res = await loginApi.Login(username,password,expiredTimeBool, recaptchaToken);
	IdleLock.Reset();
	Storage.SetItem("authenticated","1");
    roleApi.SetSession(res);
    Storage.SetItem("nodeId",res.nodeId);

    if (roleApi.HasPermission(18)) {
      const nodesRes = await dashboardApi.Nodes();
      Storage.SetItem("nodes", JSON.stringify(nodesRes));
    }

    setTimeout(()=>{
      useRe.replace(takeLoginRedirect(useRe.currentRoute.value.query.redirect));
    },1500)
  }catch(err){
	msg.value = err;
    disabled.value = false;
  }
}

function googleLogin(){
	rememberLoginRedirect(useRe.currentRoute.value.query.redirect);
	window.location.href = uiURL("api/v1/auth/google").href;
}

const {user,title} = toRefs(formData);
</script>

<style scoped>
.login-page {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  min-height: 100dvh;
  padding: 2rem;
  background: #f4f6f9;
  color: #334155;
}

.login-shell {
  display: grid;
  grid-template-columns: minmax(0, 0.95fr) minmax(0, 1.05fr);
  width: 100%;
  max-width: 1120px;
  min-height: 680px;
  border: 1px solid #e2e8f0;
  border-radius: 20px;
  background: #fff;
  box-shadow: 0 12px 40px rgba(15, 23, 42, 0.055);
}

.login-brand {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 3rem;
  min-width: 0;
  padding: 2.5rem;
  border-radius: 19px 0 0 19px;
  background: linear-gradient(150deg, #1e293b 0%, #192337 100%);
  color: #f8fafc;
}

.brand-heading {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  font-size: 1rem;
  font-weight: 600;
  overflow-wrap: anywhere;
}

.brand-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 42px;
  width: 42px;
  height: 42px;
  border: 1px solid rgba(167, 139, 250, 0.25);
  border-radius: 11px;
  background: rgba(167, 139, 250, 0.12);
  color: #c4b5fd;
}

.brand-eyebrow,
.login-eyebrow {
  display: block;
  margin-bottom: 1rem;
  font-size: 0.6875rem;
  font-weight: 600;
  letter-spacing: 0.12em;
}

.brand-eyebrow {
  color: #c4b5fd;
}

.brand-content h2 {
  margin: 0 0 1rem;
  font-size: clamp(1.75rem, 2.6vw, 2.5rem);
  font-weight: 600;
  line-height: 1.3;
  letter-spacing: -0.025em;
}

.brand-content > p {
  max-width: 23rem;
  margin: 0;
  color: #cbd5e1;
  font-size: 0.9375rem;
  line-height: 1.8;
}

.brand-features {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  margin: 2rem 0 0;
  padding: 0;
  list-style: none;
}

.brand-features li {
  display: flex;
  align-items: center;
  gap: 0.875rem;
  color: #cbd5e1;
  font-size: 0.8125rem;
}

.feature-number {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: 1px solid #475569;
  border-radius: 7px;
  color: #c4b5fd;
  font-family: var(--bs-font-monospace);
  font-size: 0.6875rem;
}

.brand-footer {
  padding-top: 1rem;
  border-top: 1px solid rgba(203, 213, 225, 0.12);
  color: #94a3b8;
  font-size: 0.75rem;
}

.login-panel {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 2rem;
  min-width: 0;
  padding: 3rem;
}

.login-card {
  width: 100%;
  max-width: 380px;
}

.login-heading {
  margin-bottom: 2rem;
}

.login-eyebrow {
  margin-bottom: 0.625rem;
  color: #64748b;
}

.login-heading h1 {
  margin: 0 0 0.625rem;
  color: #1e293b;
  font-size: 1.75rem;
  font-weight: 600;
  letter-spacing: -0.025em;
}

.login-heading p {
  margin: 0;
  color: #6c757d;
  font-size: 0.875rem;
  line-height: 1.6;
}

.login-fields {
  display: flex;
  flex-direction: column;
  gap: 1.125rem;
}

.login-field label {
  display: block;
  margin-bottom: 0.5rem;
  color: #475569;
  font-size: 0.8125rem;
  font-weight: 500;
}

.login-field .form-control {
  min-height: 44px;
  padding: 0.625rem 0.875rem;
  border-color: #e2e8f0;
  border-radius: 8px;
  background: #fff;
  color: #334155;
  font-size: 0.875rem;
}

.login-field .form-control::placeholder {
  color: #94a3b8;
}

.login-field .form-control:focus {
  border-color: #93c5fd;
  box-shadow: 0 0 0 3px rgba(13, 110, 253, 0.08);
}

.remember-login {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin: 1.25rem 0;
  padding: 0;
}

.remember-login .form-check-input {
  flex-shrink: 0;
  margin: 0;
  border-color: #cbd5e1;
  cursor: pointer;
}

.remember-login .form-check-label {
  color: #64748b;
  font-size: 0.8125rem;
  cursor: pointer;
}

.login-submit,
.google-login {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.625rem;
  width: 100%;
  min-height: 44px;
  border-radius: 8px;
  font-size: 0.875rem;
  font-weight: 500;
}

.login-submit {
  box-shadow: 0 2px 4px rgba(13, 110, 253, 0.1);
}

.login-error {
  min-height: 1.25rem;
  margin-top: 0.75rem;
  color: #b02a37;
  font-size: 0.8125rem;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.login-error:not(:empty) {
  padding: 0.625rem 0.75rem;
  border: 1px solid #f5d6da;
  border-radius: 7px;
  background: #fff5f5;
}

.google-login {
  --bs-btn-color: #475569;
  --bs-btn-bg: #fff;
  --bs-btn-border-color: #e2e8f0;
  --bs-btn-hover-color: #334155;
  --bs-btn-hover-bg: #f8f9fb;
  --bs-btn-hover-border-color: #cbd5e1;
  --bs-btn-active-color: #334155;
  --bs-btn-active-bg: #f1f5f9;
  --bs-btn-active-border-color: #cbd5e1;
  margin-top: 0.75rem;
}

.login-footer {
  color: #64748b;
  font-size: 0.75rem;
  text-align: center;
}

@media (max-width: 991.98px) {
  .login-page {
    padding: 1.5rem;
  }

  .login-brand {
    padding: 2rem;
  }

  .login-panel {
    padding: 2rem;
  }
}

@media (max-width: 767.98px) {
  .login-page {
    align-items: flex-start;
    padding: 1rem;
  }

  .login-shell {
    grid-template-columns: minmax(0, 1fr);
    min-height: auto;
    max-width: 480px;
    border-radius: 14px;
  }

  .login-brand {
    gap: 1.25rem;
    padding: 1.5rem;
    border-radius: 13px 13px 0 0;
  }

  .brand-content h2 {
    font-size: 1.375rem;
  }

  .brand-content h2 br {
    display: none;
  }

  .brand-content > p,
  .brand-eyebrow,
  .brand-features,
  .brand-footer {
    display: none;
  }

  .login-panel {
    gap: 1.5rem;
    padding: 2rem 1.5rem;
  }

  .login-heading {
    margin-bottom: 1.5rem;
  }

  .login-heading h1 {
    font-size: 1.5rem;
  }
}

@media (prefers-reduced-motion: reduce) {
  .login-page *,
  .login-page *::before,
  .login-page *::after {
    transition: none !important;
  }
}
</style>
