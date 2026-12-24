<template>
  <div class="card">
    <div class="card-header bg-secondary text-white">
      {{ $t('ui.stats') }}
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.totalConnectionsReceived') }}</label>
      <div class="col-sm-5">
        {{ stats.total_connections_received }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.totalCommandsProcessed') }}</label>
      <div class="col-sm-5">
        {{ stats.total_commands_processed }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.instantaneousOpsPerSec') }}</label>
      <div class="col-sm-5">
        {{ stats.instantaneous_ops_per_sec }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.totalNetInputBytes') }}</label>
      <div class="col-sm-5">
        {{ stats.total_net_input_bytes }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.totalNetOutputBytes') }}</label>
      <div class="col-sm-5">
        {{ stats.total_net_output_bytes }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.instantaneousInputKbps') }}</label>
      <div class="col-sm-5">
        {{ stats.instantaneous_input_kbps }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('labels.outputRate') }}</label>
      <div class="col-sm-5">
        {{ stats.instantaneous_output_kbps }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.rejectedConnections') }}</label>
      <div class="col-sm-5">
        {{ stats.rejected_connections }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.expiredKeys') }}</label>
      <div class="col-sm-5">
        {{ stats.expired_keys }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.evictedKeys') }}</label>
      <div class="col-sm-5">
        {{ stats.evicted_keys }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.keyspaceHits') }}</label>
      <div class="col-sm-5">
        {{ stats.keyspace_hits }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.keyspaceMisses') }}</label>
      <div class="col-sm-5">
        {{ stats.keyspace_misses }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.latestForkUsec') }}</label>
      <div class="col-sm-5">
        {{ stats.latest_fork_usec }}
      </div>
    </div>
    <div class="mb-3 row text-start p-015">
      <label class="col-sm-7 col-form-label">{{ $t('ui.migrateCachedSockets') }}</label>
      <div class="col-sm-5">
        {{ stats.migrate_cached_sockets }}
      </div>
    </div>

  </div>
</template>
<script setup>
import {defineProps} from "vue";

const props = defineProps({
  stats:{}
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