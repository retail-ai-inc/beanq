<template>
  <div class="card">
    <div class="card-header bg-secondary text-white">
      {{ $t('ui.memory') }}
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.totalSystemMemory') }}</label>
      <div class="col-sm-5">
        {{ memory.total_system_memory_human }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.usedMemoryRss') }}</label>
      <div class="col-sm-5">
        {{ memory.used_memory_rss_human }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.usedMemoryPeak') }}</label>
      <div class="col-sm-5">
        {{ memory.used_memory_peak_human }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.usedMemory273') }}</label>
      <div class="col-sm-5">
        {{ memory.used_memory_human }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.usedMemoryLua') }}</label>
      <div class="col-sm-5">
        {{ memory.used_memory_lua_human }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.maxmemory') }}</label>
      <div class="col-sm-5">
        {{ memory.maxmemory_human }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.maxmemoryPolicy') }}</label>
      <div class="col-sm-5">
        {{ memory.maxmemory_policy }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.memoryRragmentationRatio') }}</label>
      <div class="col-sm-5">
        {{ memory.mem_fragmentation_ratio }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.memoryAllocator') }}</label>
      <div class="col-sm-5">
        {{ memory.mem_allocator }}
      </div>
    </div>

  </div>
</template>
<script setup>
import {defineProps} from "vue";

const props = defineProps({
  memory:{}
})

</script>
<style>
.p-015 {
  padding: 0 1.5rem;
}
.p-015 label {
  font-weight: bold;
}
</style>