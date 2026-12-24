<template>
  <div class="tab-pane fade" id="google-recaptcha-pan" role="tabpanel" aria-labelledby="google-recaptcha-tab" tabindex="0">
  <div class="tab-pane fade show active" >
    <div class="container">
      <div class="row g-3 align-items-center m-2">
        <div class="lead fs-6">
          <p>{{ $t('ui.forAccountSecurityBeanQUsesGoogleCloudFraudDefense') }}</p>
          <i18n-t keypath="labels.recaptchaHelp" tag="p" scope="global">
            <template #siteKey><a href="https://console.cloud.google.com/security/recaptcha/keys" target="_blank">{{ $t('ui.universalSiteKey') }}</a></template>
            <template #apiKey><a href="https://console.cloud.google.com/apis/credentials" target="_blank">{{ $t('ui.apiKey') }}</a></template>
          </i18n-t>
        </div>
        <div class="col-1 text-end">
          <label for="isActive" class="col-form-label">{{ $t('ui.activeLabel') }}</label>
        </div>
        <div class="col-6">
          <div class="form-check form-switch">
            <input class="form-check-input" type="checkbox" role="switch" id="isActive" checked v-model="googleRecaptcha.active" style="width: 65px;height:15px;cursor: pointer;">
            <label class="form-check-label" for="isActive">{{ $t('ui.openToUse') }}</label>
          </div>
        </div>

      </div>

      <div class="row g-3 align-items-center m-2">
        <div class="col-1 text-end">
          <label for="projectId" class="col-form-label">{{ $t('ui.projectid') }}</label>
        </div>
        <div class="col-6">
          <input type="text" id="projectId" class="form-control" v-model="googleRecaptcha.projectId">
        </div>
      </div>
      <div class="row g-3 align-items-center m-2">
        <div class="col-1 text-end">
          <label for="siteKey" class="col-form-label">{{ $t('ui.sitekey') }}</label>
        </div>
        <div class="col-6">
          <input type="text" id="siteKey" class="form-control" v-model="googleRecaptcha.siteKey"
                >
        </div>
      </div>

      <div class="row g-3 align-items-center m-2">
        <div class="col-1 text-end">
          <label for="apiKey" class="col-form-label">{{ $t('ui.apikey') }}</label>
        </div>
        <div class="col-6">
          <input type="text" id="apiKey" class="form-control" v-model="googleRecaptcha.apiKey"
                >
        </div>
      </div>
      </div>
    </div>
  </div>
</template>
<script setup>
import { ref,defineProps,computed,defineEmits } from "vue";
const props = defineProps(["modelValue"]);
const emit = defineEmits(['update:modelValue']);

const googleRecaptcha = computed({
  get() {
    return props['modelValue'];
  },
  set(newValue) {
    emit('update:modelValue', newValue);
  },
});

</script>