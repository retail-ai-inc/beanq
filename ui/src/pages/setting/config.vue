<template>
  <div class="config container-fluid">
      <header class="config-page-header">
      <div>
        <h5>{{ $t('config') }}</h5>
        <p>{{ $t('ui.manageAuthenticationNotificationServicesAndAlertRules') }}</p>
      </div>
      <span class="page-context">{{ $t('ui.administrationSettings') }}</span>
    </header>
      <div class="row">
        <div class="col">

          <nav class="config-navigation" :aria-label="$t('ui.configurationSections')">
            <div class="nav nav-tabs" id="nav-tab" role="tablist">
              <button v-for="(section, index) in sections" :key="section.name" class="nav-link"
                      :class="{active: activeSection === section.name}" :id="`${section.name}-tab`"
                      type="button" role="tab" :aria-controls="section.panel"
                      :aria-selected="activeSection === section.name" :tabindex="activeSection === section.name ? 0 : -1"
                      @click="selectSection(index)" @keydown.right.prevent="selectSection(index + 1, true)"
                      @keydown.left.prevent="selectSection(index - 1, true)" @keydown.home.prevent="selectSection(0, true)"
                      @keydown.end.prevent="selectSection(sections.length - 1, true)">{{ $t(section.label) }}</button>
            </div>
          </nav>


          <div class="tab-content config-panels" id="myTabContent">
            <!--google credential-->
            <Google v-show="activeSection === 'google'" class="tab-pane show active form-pane"
                     id="google-pan"
                     role="tabpanel" aria-labelledby="google-tab" tabindex="0"
                     v-model="form.google"
            />
            <GoogleRecaptcha v-show="activeSection === 'google-recaptcha'" class="tab-pane show active form-pane"
                     id="google-recaptcha-pan"
                     role="tabpanel"
                     aria-labelledby="google-recaptcha-tab"
                     tabindex="0"
                     v-model="form.googleRecaptcha"
            />
            <!--smtp-->
            <Smtp v-show="activeSection === 'smtp'" class="tab-pane show active form-pane email-pane"
                  id="smtp-pan"
                  role="tabpanel"
                  aria-labelledby="smtp-tab"
                  tabindex="0"
                  v-model="form.email"
            />

            <Slack v-show="activeSection === 'slack'" class="tab-pane show active form-pane"
                      id="slack-pane"
                      role="tabpanel"
                      aria-labelledby="slack-tab"
                      tabindex="0"
                      v-model="form.slack"
            />
            <!--alert rule-->
            <AlertRule v-show="activeSection === 'alert-rule'" class="tab-pane show active rule-pane"
                      id="alert-rule-pane"
                      role="tabpanel"
                      aria-labelledby="alert-rule-tab"
                      tabindex="0"
                      v-model="form.rule"
                      @onTestNotify="onTestNotify"
            />

          </div>
          <div class="config-save-bar">
            <span>{{ $t('ui.configurationSettings') }}</span>
            <button class="btn btn-primary" type="button" @click="edit">{{$t('save')}}</button>
          </div>
        </div>
      </div>
    <Btoast :id="toastId" ref="toastRef"></Btoast>
    <LoginModal :id="noticeId" ref="loginModal"/>
  </div>
</template>
<script setup>
import {ref,watch,onMounted,nextTick} from 'vue';
const sections = [
  {name: 'google', panel: 'google-pan', label: 'ui.googleLogin'},
  {name: 'google-recaptcha', panel: 'google-recaptcha-pan', label: 'ui.googleFraudDefense'},
  {name: 'smtp', panel: 'smtp-pan', label: 'ui.email'},
  {name: 'slack', panel: 'slack-pane', label: 'labels.slack'},
  {name: 'alert-rule', panel: 'alert-rule-pane', label: 'ui.alertRule'},
];
const activeSection = ref('google');
async function selectSection(index, focus = false) {
  const section = sections[(index + sections.length) % sections.length];
  activeSection.value = section.name;
  if (focus) {
    await nextTick();
    document.getElementById(`${section.name}-tab`)?.focus();
  }
}

import Btoast from "../components/btoast.vue";
import LoginModal from "../components/loginModal.vue";
import i18n from "i18n";
import Delete_icon from "./delete_icon.vue";
import Google from "./config/google.vue";
import GoogleRecaptcha from "./config/googleRecaptcha.vue";
import Smtp from "./config/smtp.vue";
import SendGrid from "./config/sendGrid.vue";
import AlertRule from "./config/alertRule.vue";
import Slack from "./config/slack.vue";

const [noticeId,loginModal] = [ref("configBackdrop"),ref("loginModal")];
const [toastId,toastRef] = [ref("toast-" + Math.random().toString(36)),ref("toastRef")]
const googleCallback = uiURL("api/v1/auth/google/callback").href;

const form = ref({
  google:{
    clientId: "",
    clientSecret: "",
    callBackUrl: googleCallback,
  },
  googleRecaptcha:{
    active:false,
    projectId:"",
    siteKey:"",
    apiKey:""
  },
  email:{
    used:"smtp",
    smtp:{
      host: "",
      port: "",
      user: "",
      password: "",
    },
    sendGrid:{
      key:"",
      fromName:"",
      fromAddress:""
    }
  },
  slack:{
    botAuthToken:""
  },
  rule:{
    when:[],
    if:[],
    then:[]
  }
});


const [triggers,filters,actions] = [
    ref([{key:"dlq",value:"dlq",text:"A new DLQ message is sent to the DLQ topic."},
      {key:"fail",value:"fail",text:"Consumer message failed"},
      {key:"system",value:"system",text:"Beanq system error"}]),
    ref([{key:"default-channel",value:"default-channel"},{key:"order-channel",value:"order-channel"}]),
    ref([{key:"slack",value:"slack"},{key:"email",value:"email"}])
];

onMounted(()=>{
  list();
})

const onTestNotify = async (param) => {

  try {
    let {used,smtp,sendGrid:grid} = form.value.email;

    let data = {
      used:used,
      smtp:{
        host: smtp.host,
        port: smtp.port,
        user: smtp.user,
        password: smtp.password,
      },
      sendGrid:{
        key: grid.key,
        fromName: grid.fromName,
        fromAddress: grid.fromAddress
      },
      tools:param,
      slack:{
        botAuthToken: form.value.slack.botAuthToken
      }
    }

	let res = await request.post("notifications/test",data, {
      headers: {
        'Content-Type': 'application/json',
      },
    });
    toastRef.value.show("success");
  }catch (e) {
    toastRef.value.show(e);
  }
}

const list = async () => {
  try {
    let res = await configApi.getConfig();

    if(res?.google){
      // The read-only callback field follows the current public UI address.
      form.value.google = {...res.google, callBackUrl: googleCallback};
    }
    if(res?.googleReCAPTCHA){
      form.value.googleRecaptcha = res.googleReCAPTCHA;
    }
    form.value.email.used = res?.email?.used || "smtp";
    if(res?.email.smtp){
      form.value.email.smtp = res.email.smtp;
    }
    if(res?.email.sendGrid){
      form.value.email.sendGrid = res.email.sendGrid;
    }
    if(res?.rule){
      let rule = res.rule;
      form.value.rule = rule;
    }
    if(res?.slack){
      form.value.slack = res.slack;
    }
console.log(form.value)
  }catch (err) {
    //401 error
    if (err?.response?.status === 401){
      loginModal.value.error(err);
      return;
    }
    //normal error
    toastRef.value.show(err);
  }
}

const edit = async () => {

  let value = form.value || {};

  let result = {
    google:{
      clientId: value.google.clientId,
      clientSecret: value.google.clientSecret,
      callBackUrl: form.value.google.callBackUrl,
    },
    googleRecaptcha:{
      active:value.googleRecaptcha.active,
      projectId:value.googleRecaptcha.projectId,
      siteKey:value.googleRecaptcha.siteKey,
      apiKey:value.googleRecaptcha.apiKey
    },
    email:{
      used:value.email.used,
      smtp:{
        host: value.email.smtp.host,
        port: value.email.smtp.port,
        user: value.email.smtp.user,
        password: value.email.smtp.password,
      },
      sendGrid:{
        key: value.email.sendGrid.key,
        fromName: value.email.sendGrid.fromName,
        fromAddress: value.email.sendGrid.fromAddress
      }
    },
    slack:{
      botAuthToken: value.slack.botAuthToken
    },
    rule:{
      when: value.rule.when,
      if: value.rule.if,
      then: value.rule.then
    }
  }

  try {
    let res = await configApi.updateConfig(result);
    toastRef.value.show("success");
  }catch (err) {
    //401 error
    if (err?.response?.status === 401){
      loginModal.value.error(err);
      return;
    }
    //normal error
    toastRef.value.show(err);
  }
}
</script>


<style scoped>
.config {
  padding: 0;
}

.config-page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1.5rem;
}

.config-page-header h5 {
  margin: 0 0 0.375rem;
  font-size: 1.25rem;
  font-weight: 600;
}

.config-page-header p {
  margin: 0;
  color: #6c757d;
  font-size: 0.875rem;
}

.page-context {
  padding: 0.375rem 0.625rem;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  color: #64748b;
  font-size: 0.75rem;
  white-space: nowrap;
}

.config-navigation {
  margin-bottom: 1rem;
  padding: 0.375rem;
  border: 1px solid #e9ecef;
  border-radius: 0.75rem;
  background: #f8f9fb;
}

.config-navigation .nav-tabs {
  gap: 0.375rem;
  border: 0;
}

.config-navigation .nav-link {
  margin: 0;
  padding: 0.625rem 1rem;
  border: 1px solid transparent;
  border-radius: 7px;
  color: #64748b;
  font-size: 0.875rem;
  font-weight: 500;
}

.config-navigation .nav-link:hover {
  background: #f1f5f9;
  color: #334155;
}

.config-navigation .nav-link.active {
  border-color: #e2e8f0;
  background: #fff;
  color: #0d6efd;
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.04);
}

.config-navigation .nav-link:focus-visible {
  outline: 2px solid #93c5fd;
  outline-offset: 2px;
}

.config-panels {
  padding: 1.5rem;
  border: 1px solid #e2e8f0;
  border-radius: 0.75rem 0.75rem 0 0;
  background: #fff;
  box-shadow:
    0 -1px 4px rgba(0, 0, 0, 0.025),
    0 2px 4px rgba(0, 0, 0, 0.03),
    0 0 2px rgba(0, 0, 0, 0.018);
}

.config-panels :deep(.container) {
  width: 100%;
  max-width: none;
  padding: 0;
}

.config-panels :deep(.form-pane .container) {
  max-width: 52rem;
  margin-left: 0;
}

.config-panels :deep(.form-pane .row.g-3) {
  --bs-gutter-x: 0;
  --bs-gutter-y: 0;
  gap: 0.375rem;
  margin: 0 0 1.25rem !important;
}

.config-panels :deep(.form-pane .col-1),
.config-panels :deep(.form-pane .col-2),
.config-panels :deep(.form-pane .col-6) {
  width: 100%;
  text-align: left !important;
}

.config-panels :deep(.form-pane .col-3) {
  display: none;
}

.config-panels :deep(.col-form-label) {
  padding: 0;
  color: #64748b;
  font-size: 0.8125rem;
  font-weight: 500;
}

.config-panels :deep(.form-pane .input-group) {
  margin-bottom: 0 !important;
}

.config-panels :deep(.lead) {
  margin: 0 0 1rem;
  padding: 1rem 1.125rem;
  border: 1px solid #e9ecef;
  border-radius: 8px;
  background: #f8f9fb;
  color: #64748b;
  font-size: 0.875rem !important;
  font-weight: 400;
  line-height: 1.75;
}

.config-panels :deep(.lead strong) {
  color: #475569;
  font-weight: 600;
}

.config-panels :deep(.form-control),
.config-panels :deep(.form-select) {
  min-height: 38px;
  border-color: #e2e8f0;
  border-radius: 6px;
  color: #475569;
  font-size: 0.875rem;
}

.config-panels :deep(.form-control::placeholder) {
  color: #94a3b8;
}

.config-panels :deep(.form-control:focus),
.config-panels :deep(.form-select:focus) {
  border-color: #93c5fd;
  box-shadow: 0 0 0 3px rgba(13, 110, 253, 0.08);
}

.config-panels :deep(.form-control:disabled) {
  background: #f8f9fb;
  color: #64748b;
}

.config-panels :deep(.form-check-label) {
  color: #475569;
  font-size: 0.875rem;
}

.config-panels :deep(.form-switch) {
  display: flex;
  align-items: center;
  gap: 0.625rem;
  padding-left: 0;
}

.config-panels :deep(.form-switch .form-check-input) {
  width: 2.5rem !important;
  height: 1.25rem !important;
  margin: 0;
}

.config-panels :deep(.email-pane .container > .form-select) {
  width: 100%;
  margin: 0 0 1.5rem !important;
  border: 1px solid #e2e8f0 !important;
  background: #f8f9fb;
}

.config-save-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 1rem 1.5rem;
  border: 1px solid #e2e8f0;
  border-top: 0;
  border-radius: 0 0 0.75rem 0.75rem;
  background: #f8f9fb;
}

.config-save-bar > span {
  color: #6c757d;
  font-size: 0.75rem;
}

.config-save-bar .btn,
.config-panels :deep(.btn) {
  min-height: 38px;
  padding: 0.375rem 1rem;
  border-radius: 6px;
  font-size: 0.875rem;
  font-weight: 500;
}

.config-save-bar .btn {
  min-width: 112px;
}

.config-panels :deep(.rule-step) {
  margin: 0 0 1.25rem !important;
  padding: 1rem;
  border: 1px solid #e9ecef;
  border-radius: 10px;
  background: #f8f9fb;
}

.config-panels :deep(.rule-step > .col) {
  min-width: 0;
}

.config-panels :deep(.rule-step .cond-pre) {
  display: inline-block;
  margin-right: 0.375rem;
  padding: 0.25rem 0.625rem;
  border-radius: 5px;
  background: #eaf2ff;
  color: #0d6efd;
  font-size: 0.75rem;
  font-weight: 600;
}

.config-panels :deep(.rule-step .col > div:first-child) {
  margin-bottom: 0.75rem;
  color: #64748b;
  line-height: 1.7;
}

.config-panels :deep(.rule-entry) {
  gap: 0.75rem;
  border: 1px solid #e2e8f0;
  background: #fff;
  color: #475569;
  font-size: 0.875rem;
  overflow-wrap: anywhere;
}

.config-panels :deep(.rule-entry > div:first-child) {
  min-width: 0;
}

.config-panels :deep(.rule-pane .dropdown-toggle.btn-primary) {
  --bs-btn-color: #475569;
  --bs-btn-bg: #fff;
  --bs-btn-border-color: #e2e8f0;
  --bs-btn-hover-color: #0d6efd;
  --bs-btn-hover-bg: #eff6ff;
  --bs-btn-hover-border-color: #bfdbfe;
  --bs-btn-active-color: #0d6efd;
  --bs-btn-active-bg: #eff6ff;
  --bs-btn-active-border-color: #bfdbfe;
}

.config-panels :deep(.dropdown-menu) {
  padding: 0.375rem;
  border-color: #e2e8f0;
  border-radius: 8px;
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.08);
  font-size: 0.875rem;
}

.config-panels :deep(.dropdown-item) {
  padding: 0.5rem 0.75rem;
  border-radius: 5px;
  color: #475569;
}

.config-panels :deep(.dropdown-item:hover) {
  background: #f1f5f9;
  color: #0d6efd;
}

.config-panels :deep(.notification-fields) {
  flex-wrap: wrap;
  gap: 0.5rem;
  font-size: 0.8125rem;
}

.config-panels :deep(.notification-fields > span) {
  min-width: 0;
  max-width: 100%;
}

.config-panels :deep(.rule-pane .btn-success) {
  --bs-btn-color: #198754;
  --bs-btn-bg: #edf7f1;
  --bs-btn-border-color: #cce8d8;
  --bs-btn-hover-color: #146c43;
  --bs-btn-hover-bg: #dff1e6;
  --bs-btn-hover-border-color: #b7ddc8;
}

@media (max-width: 767.98px) {
  .config-page-header {
    align-items: flex-start;
    flex-direction: column;
  }

  .config-panels {
    padding: 1rem;
  }

  .config-navigation .nav-link {
    padding: 0.5rem 0.75rem;
    font-size: 0.8125rem;
  }

  .config-panels :deep(.rule-entry .col-2),
  .config-panels :deep(.rule-entry .col-8) {
    width: 100%;
    text-align: left !important;
  }

  .config-save-bar {
    padding: 1rem;
  }
}
</style>
