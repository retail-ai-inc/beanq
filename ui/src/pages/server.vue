<template>
    <div>
        <span class="example">{{ $t('ui.server') }}</span>
    </div>
</template>
  
  
<script>

export default {
    components: {
    },
    data() {
        return {
            color: 'blue',
        }
    }
}
</script>
  
<style scoped>
.example {
    color: v-bind('color');
}
</style>
  
  