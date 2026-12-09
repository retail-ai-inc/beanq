<template>
  <div class="no-message" style="text-align: center">
    <slot name="content">
      {{$t('noMsg')}}
    </slot>
  </div>
</template>
<script setup>

</script>

<style scoped>
.no-message.log-empty-state {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 240px;
  padding: 2rem 1rem;
  box-sizing: border-box;
  color: #6c757d;
  font-size: 0.875rem;
  line-height: 1.6;
}
</style>
