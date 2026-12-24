<template>
  <div class="tab-pane fade" id="send-grid-pane" role="tabpanel" aria-labelledby="send-grid-tab" tabindex="0">
    <div class="container">
      <div class="row g-3 align-items-center m-2">
        <div class="col-1 text-end">
          <label for="sendgrid-api-key" class="col-form-label">{{ $t('ui.key376') }}</label>
        </div>
        <div class="col-6">
          <input type="text" id="sendgrid-api-key" class="form-control" v-model="grid.key" required>
        </div>
      </div>

      <div class="row g-3 align-items-center m-2">
        <div class="col-1 text-end">
          <label for="sendgrid-sender-name" class="col-form-label">{{ $t('ui.fromname') }}</label>
        </div>
        <div class="col-6">
          <input type="text" id="sendgrid-sender-name" class="form-control" v-model="grid.fromName" required>
        </div>
      </div>

      <div class="row g-3 align-items-center m-2">
        <div class="col-1 text-end">
          <label for="sendgrid-sender-address" class="col-form-label">{{ $t('ui.fromaddress') }}</label>
        </div>
        <div class="col-6">
          <input type="text" id="sendgrid-sender-address" class="form-control" v-model="grid.fromAddress" required>
        </div>
      </div>

    </div>

  </div>
</template>
<script setup>
import { defineProps,computed,defineEmits } from "vue";
const props = defineProps(["modelValue"]);
const emit = defineEmits(['update:modelValue']);

const grid = computed({
  get() {
    return props['modelValue'];
  },
  set(newValue) {
    emit('update:modelValue', newValue);
  },
});

</script>