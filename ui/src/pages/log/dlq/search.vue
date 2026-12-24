<template>
  <section class="event-filters" :aria-label="$t('ui.filterLogRecords')">
    <div class="filter-heading">
      <h6>{{ $t('ui.filters') }}</h6>
      <span>{{ $t('ui.narrowDownDeadLettersByTypeStatusTopicOr') }}</span>
    </div>
    <div class="filter-grid">
      <div class="filter-field">
        <label for="formMoodType">{{ $t('ui.moodType') }}</label>
        <select class="form-select" :aria-label="$t('ui.moodType')" id="formMoodType" name="formMoodType" style="cursor: pointer" v-model="form.moodType">
                <option selected value="">{{ $t('ui.moodType') }}</option>
                <option value="normal">{{ $t('ui.normal') }}</option>
                <option value="delay">{{ $t('ui.delay') }}</option>
                <option value="sequential">{{ $t('ui.sequential') }}</option>
              </select>
      </div>
      <div class="filter-field">
        <label for="formStatus">{{ $t('ui.status') }}</label>
        <select class="form-select" :aria-label="$t('ui.status')" id="formStatus" name="formStatus" style="cursor: pointer" v-model="form.status">
                    <option selected value="">{{ $t('ui.allStatus') }}</option>
                    <option value="published">{{ $t('ui.published') }}</option>
                    <option value="success">{{ $t('success') }}</option>
                    <option value="failed">{{ $t('fail') }}</option>
                  </select>
      </div>
      <div class="filter-field">
        <label for="formTopicName">{{ $t('ui.topic') }}</label>
        <input type="text" class="form-control" id="formTopicName" name="formTopicName"  v-model="form.topicName" :placeholder="$t('ui.topicName')">
      </div>
      <div class="filter-field">
        <label for="formId">{{ $t('ui.messageID') }}</label>
        <input type="text" class="form-control" id="formId" name="formId"  v-model="form.id" :placeholder="$t('ui.searchByMessageId')">
      </div>
      <div class="filter-actions">
        <button type="submit" class="btn btn-primary" @click="search">{{$t('search')}}</button>
      </div>
    </div>
  </section>
</template>
<script setup>
import {defineProps,defineEmits} from "vue";

const props = defineProps({
  form:{
    id:"",
    moodType:"",
    status:"",
    topicName:""
  }
})

const emits = defineEmits(['search']);
const search = function (){
  emits("search");
}
</script>

<style>
.form-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
}
</style>

<style scoped>
.event-filters {
  padding: 1.25rem;
  border: 1px solid #e9ecef;
  border-radius: 0.75rem;
  background: #f8f9fb;
}

.filter-heading {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.625rem;
  margin-bottom: 1rem;
}

.filter-heading h6 {
  margin: 0;
  font-size: 0.875rem;
  font-weight: 600;
}

.filter-heading > span {
  color: #6c757d;
  font-size: 0.75rem;
}

.filter-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) minmax(0, 1.25fr) minmax(0, 1.75fr) auto;
  align-items: end;
  gap: 0.875rem;
}

.filter-field {
  min-width: 0;
}

.filter-field label {
  display: block;
  margin-bottom: 0.375rem;
  color: #64748b;
  font-size: 0.75rem;
  font-weight: 500;
}

.form-select,
.form-control {
  min-height: 38px;
  border-color: #e2e8f0;
  border-radius: 6px;
  background-color: #fff;
  color: #475569;
  font-size: 0.875rem;
}

.form-control::placeholder {
  color: #94a3b8;
}

.form-select:focus,
.form-control:focus {
  border-color: #93c5fd;
  box-shadow: 0 0 0 3px rgba(13, 110, 253, 0.08);
}

.filter-actions .btn {
  min-height: 38px;
  padding: 0.375rem 1.125rem;
  border-radius: 6px;
  font-size: 0.875rem;
  font-weight: 500;
}

@media (max-width: 1199.98px) {
  .filter-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .filter-actions {
    grid-column: 1 / -1;
    justify-self: end;
  }
}

@media (max-width: 575.98px) {
  .event-filters {
    padding: 1rem;
  }

  .filter-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .filter-actions,
  .filter-actions .btn {
    width: 100%;
  }
}
</style>
