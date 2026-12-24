<template>
  <select class="form-select form-select-sm language-select" :value="$i18n.locale"
          :aria-label="$t('labels.language')" @change="changeLanguage">
    <option v-for="language in languages" :key="language.flag" :value="language.flag">{{ language.label }}</option>
  </select>
</template>
<script setup>
const languages = Langs;
function changeLanguage(event) {
  setUILocale(event.target.value);
}
</script>
<style scoped>
.language-select { width: auto; max-width: 100%; margin-left: auto; margin-bottom: 1rem; }
</style>
