<template>

  <div class="tab-pane fade" id="smtp-pan" role="tabpanel" aria-labelledby="smtp-tab" tabindex="0">

  <div class="container">

    <select class="form-select"
            size="3"
            :aria-label="$t('ui.size3Select')"
            style="border: none;overflow: hidden;margin-top: 20px;"
            v-model="email.used"
            @change="chooseSelect"
    >
      <option value="" disabled style="padding: 10px;font-weight: bold;">{{ $t('ui.chooseAnEmailServiceProvider') }}</option>
      <option value="smtp" style="padding: 10px">SMTP</option>
      <option value="sendGrid" style="padding: 10px">SendGrid</option>
    </select>
    <div class="smtp" v-if="email.used == 'smtp'">
    <div class="row g-3 align-items-center m-2">
      <div class="col-1 text-end">
        <label for="smtp-host" class="col-form-label">{{ $t('ui.host383') }}</label>
      </div>
      <div class="col-6">
        <input type="text" id="smtp-host" class="form-control" v-model="email.smtp.host" required>
      </div>
    </div>

    <div class="row g-3 align-items-center m-2">
      <div class="col-1 text-end">
        <label for="smtp-port" class="col-form-label">{{ $t('ui.port384') }}</label>
      </div>
      <div class="col-6">
        <input type="text" id="smtp-port" class="form-control" v-model="email.smtp.port" required>
      </div>
    </div>

    <div class="row g-3 align-items-center m-2">
      <div class="col-1 text-end">
        <label for="smtp-user" class="col-form-label">{{ $t('ui.user') }}</label>
      </div>
      <div class="col-6">
        <input type="text" id="smtp-user" class="form-control" v-model="email.smtp.user" required>
      </div>
    </div>
    <div class="row g-3 align-items-center m-2">
      <div class="col-1 text-end">
        <label for="smtp-password" class="col-form-label">{{ $t('ui.password386') }}</label>
      </div>
      <div class="col-6">
        <input type="text" id="smtp-password" class="form-control" v-model="email.smtp.password" required>
      </div>
    </div>
    </div>
    <div class="sendGrid" v-if="email.used == 'sendGrid'">
      <div class="row g-3 align-items-center m-2">
        <div class="col-1 text-end">
          <label for="sendgrid-key" class="col-form-label">{{ $t('ui.key376') }}</label>
        </div>
        <div class="col-6">
          <input type="text" id="sendgrid-key" class="form-control" v-model="email.sendGrid.key" required>
        </div>
      </div>

      <div class="row g-3 align-items-center m-2">
        <div class="col-1 text-end">
          <label for="sendgrid-from-name" class="col-form-label">{{ $t('ui.fromname') }}</label>
        </div>
        <div class="col-6">
          <input type="text" id="sendgrid-from-name" class="form-control" v-model="email.sendGrid.fromName" required>
        </div>
      </div>

      <div class="row g-3 align-items-center m-2">
        <div class="col-1 text-end">
          <label for="sendgrid-from-address" class="col-form-label">{{ $t('ui.fromaddress') }}</label>
        </div>
        <div class="col-6">
          <input type="text" id="sendgrid-from-address" class="form-control" v-model="email.sendGrid.fromAddress" required>
        </div>
      </div>
    </div>
  </div>

</div>
</template>
<script setup>
import { defineProps,computed,defineEmits } from "vue";
const props = defineProps(["modelValue"]);
const emit = defineEmits(['update:modelValue']);

const email = computed({
  get() {
    return props['modelValue'];
  },
  set(newValue) {
    emit('update:modelValue', newValue);
  },
});

</script>