<template>
  <div class="text-center loading-indicator">
    <div class="spinner-border" role="status">
      <span class="visually-hidden">{{ $t('ui.loading') }}</span>
    </div>
  </div>
</template>
<script setup>
</script>

<style scoped>
.loading-indicator.log-loading-state {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 240px;
  padding: 2rem 1rem;
  box-sizing: border-box;
  color: #64748b;
}

.log-loading-state .spinner-border {
  width: 1.75rem;
  height: 1.75rem;
  border-width: 2px;
}
</style>
