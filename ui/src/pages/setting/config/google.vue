<template>
  <div class="tab-pane fade show active" >
    <div class="container">
      <div class="row g-3 align-items-center m-2">
        <i18n-t keypath="labels.googleHelp" tag="p" class="lead fs-6" scope="global">
          <template #clientId><strong>{{ $t('ui.clientId') }}</strong></template>
          <template #clientSecret><strong>{{ $t('ui.clientSecret') }}</strong></template>
          <template #console><a href="https://console.cloud.google.com/" target="_blank">{{ $t('ui.googleCloudConsole') }}</a></template>
        </i18n-t>
        <div class="col-1 text-end">
          <label for="clientId" class="col-form-label">{{ $t('ui.clientIdLabel') }}</label>
        </div>
        <div class="col-6">
          <input type="text" id="clientId" class="form-control" v-model="google.clientId"
                >
        </div>
      </div>

      <div class="row g-3 align-items-center m-2">
        <div class="col-1 text-end">
          <label for="clientSecret" class="col-form-label">{{ $t('ui.clientSecretLabel') }}</label>
        </div>
        <div class="col-6">
          <input type="text" id="clientSecret" class="form-control" v-model="google.clientSecret">
        </div>
      </div>

      <div class="row g-3 align-items-center m-2">
        <div class="col-1 text-end">
          <label for="callBackUrl" class="col-form-label">{{ $t('ui.callbackUrlLabel') }}</label>
        </div>
        <div class="col-6">

          <div class="input-group mb-3">
            <input type="url" id="callBackUrl" disabled readonly class="form-control" v-model="google.callBackUrl" :aria-label="$t('ui.textInputWithDropdownButton')">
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

const google = computed({
  get() {
    return props['modelValue'];
  },
  set(newValue) {
    emit('update:modelValue', newValue);
  },
});

const credentials = ref("https://console.cloud.google.com/apis/credentials?pli=1&inv=1&invt=Abs9TA");

</script>