<template>
  <div class="redis container-fluid">
    <header class="redis-page-header">
      <div>
        <h5>Redis Overview</h5>
        <p>Inspect resource usage, server information and runtime activity.</p>
      </div>
      <span class="page-context">Infrastructure / Redis</span>
    </header>

    <section class="redis-summary" aria-label="Redis key metrics">
      <dl class="summary-metrics">
        <div class="summary-metric">
          <dt>Used memory</dt>
          <dd>{{ info.used_memory_human ?? '—' }}</dd>
        </div>
        <div class="summary-metric">
          <dt>Connected clients</dt>
          <dd>{{ clients.connected_clients ?? '—' }}</dd>
        </div>
        <div class="summary-metric">
          <dt>Operations / sec</dt>
          <dd>{{ stats.instantaneous_ops_per_sec ?? '—' }}</dd>
        </div>
        <div class="summary-metric">
          <dt>Redis version</dt>
          <dd>{{ info.redis_version ?? '—' }}</dd>
        </div>
      </dl>
    </section>

    <div class="section-heading">
      <h6>Resources &amp; server</h6>
      <span>CPU, memory and server details</span>
    </div>
    <div class="resource-grid">
      <section class="metric-panel cpu-panel">
        <header class="panel-heading">
          <h6>CPU</h6>
          <p>System and user CPU time</p>
        </header>
        <dl class="metric-list">
          <div class="metric-row">
            <dt>used_cpu_sys</dt>
            <dd>{{info.used_cpu_sys}}</dd>
          </div>
          <div class="metric-row">
            <dt>used_cpu_sys_children</dt>
            <dd>{{info.used_cpu_sys_children}}</dd>
          </div>
          <div class="metric-row">
            <dt>used_cpu_user</dt>
            <dd>{{info.used_cpu_user}}</dd>
          </div>
          <div class="metric-row">
            <dt>used_cpu_user_children</dt>
            <dd>{{info.used_cpu_user_children}}</dd>
          </div>
        </dl>
      </section>
      <section class="metric-panel memory-panel">
        <header class="panel-heading">
          <h6>Memory</h6>
          <p>Allocation, usage and fragmentation</p>
        </header>
        <dl class="metric-list">
          <div class="metric-row">
            <dt>mem_fragmentation_ratio(%)</dt>
            <dd>{{info.mem_fragmentation_ratio}}</dd>
          </div>
          <div class="metric-row">
            <dt>used_memory(Byte)</dt>
            <dd>{{info.used_memory}}</dd>
          </div>
          <div class="metric-row">
            <dt>used_memory_dataset_perc</dt>
            <dd>{{info.used_memory_dataset_perc}}</dd>
          </div>
          <div class="metric-row">
            <dt>used_memory_human</dt>
            <dd>{{info.used_memory_human}}</dd>
          </div>
          <div class="metric-row">
            <dt>used_memory_peak(Byte)</dt>
            <dd>{{info.used_memory_peak}}</dd>
          </div>
          <div class="metric-row">
            <dt>used_memory_peak_human</dt>
            <dd>{{info.used_memory_peak_human}}</dd>
          </div>
          <div class="metric-row">
            <dt>used_memory_peak_perc</dt>
            <dd>{{info.used_memory_peak_perc}}</dd>
          </div>
          <div class="metric-row">
            <dt>used_memory_rss(Byte)</dt>
            <dd>{{info.used_memory_rss}}</dd>
          </div>
          <div class="metric-row">
            <dt>used_memory_rss_human</dt>
            <dd>{{info.used_memory_rss_human}}</dd>
          </div>
          <div class="metric-row">
            <dt>used_memory_lua(Byte)</dt>
            <dd>{{info.used_memory_lua}}</dd>
          </div>
          <div class="metric-row">
            <dt>used_memory_lua_human</dt>
            <dd>{{info.used_memory_lua_human}}</dd>
          </div>
        </dl>
      </section>
      <section class="metric-panel server-panel">
        <header class="panel-heading">
          <h6>Server</h6>
          <p>Version and build information</p>
        </header>
        <dl class="metric-list">
          <div class="metric-row">
            <dt>redis_build_id</dt>
            <dd>{{info.redis_build_id}}</dd>
          </div>
          <div class="metric-row">
            <dt>redis_version</dt>
            <dd>{{info.redis_version}}</dd>
          </div>
        </dl>
      </section>
    </div>

    <div class="section-heading activity-heading">
      <h6>Runtime activity</h6>
      <span>Commands, key space, clients and statistics</span>
    </div>
    <div class="redis-details">
      <div class="detail-stack">
        <Command :commands="commands"/>
        <KeySpace :keyspace="keyspace"/>
      </div>
      <div class="detail-stack">
        <Client :clients="clients"/>
        <Memory :memory="memory"/>
      </div>
      <div class="detail-stack detail-stack-stats">
        <Stats :stats="stats"/>
      </div>
    </div>
    <LoginModal :id="loginId" ref="loginModal"/>
  </div>
</template>

<script setup>

import { ref,reactive,onMounted,onUnmounted,toRefs } from "vue";
import { useRouter } from 'vueRouter';
import Command from "../components/command.vue";
import Client from "../components/client.vue";
import Memory from "../components/memory.vue";
import KeySpace from "../components/keySpace.vue";
import Stats from "../components/stats.vue";
import LoginModal from "../components/loginModal.vue";

const [loginId,loginModal] = [ref("staticBackdrop"),ref("loginModal")];
let data = reactive({
  "info":{},
  "commands": [],
  "keyspace": [],
  "clients": {},
  "stats": {},
  "memory": {},
  sse:null
});

const useRe = useRouter();

function redisSSEConnect(){

    if(data.sse){
      data.sse.close();
    }
	data.sse = sseApi.Init("redis/info/stream");
    data.sse.onopen = () => {
      console.log("success")
    }
    data.sse.addEventListener("redis_info",function (res) {
      let body = JSON.parse(res.data);
	  if (body.code !== "0000"){
		loginModal.value.error(new Error(body.msg));
        data.sse.close();
        return
      }
      Object.assign(data,body.data);
    })
    data.sse.onerror = (err)=>{
      console.log("err",err);
      data.sse.close();
      setTimeout(redisSSEConnect,3000);
    }

}

onMounted(async ()=>{

  // bootstrap tooltips
  const tooltipTriggerList = document.querySelectorAll('[data-bs-toggle="tooltip"]')
  const tooltipList = [...tooltipTriggerList].map(tooltipTriggerEl => new bootstrap.Tooltip(tooltipTriggerEl))

  redisSSEConnect();

})

onUnmounted(()=>{
  data.sse.close();
})

const{commands,clients, stats,keyspace,memory,info} = toRefs(data);
</script>

<style scoped>
.redis {
  padding: 0;
  transition: opacity 0.5s ease;
  opacity: 1;
}

.redis-page-header,
.section-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
}

.redis-page-header {
  margin-bottom: 1.5rem;
}

.redis-page-header h5 {
  margin: 0 0 0.375rem;
  font-size: 1.25rem;
  font-weight: 600;
}

.redis-page-header p {
  margin: 0;
  color: #6c757d;
  font-size: 0.875rem;
}

.page-context {
  padding: 0.375rem 0.625rem;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  color: #64748b;
  font-size: 0.75rem;
  white-space: nowrap;
}

.redis-summary {
  margin-bottom: 1.75rem;
  padding: 1.25rem 1.5rem;
  border: 1px solid #e9ecef;
  border-radius: 0.75rem;
  background: #f8f9fb;
}

.summary-metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 1.5rem;
  margin: 0;
}

.summary-metric {
  min-width: 0;
  padding-left: 1.5rem;
  border-left: 1px solid #e2e8f0;
}

.summary-metric:first-child {
  padding-left: 0;
  border-left: 0;
}

.summary-metric dt {
  color: #6c757d;
  font-size: 0.75rem;
  font-weight: 400;
}

.summary-metric dd {
  margin: 0.25rem 0 0;
  font-size: 1.5rem;
  font-weight: 600;
  line-height: 1.25;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}

.section-heading {
  align-items: baseline;
  margin-bottom: 0.75rem;
}

.section-heading h6 {
  margin: 0;
  font-size: 1rem;
  font-weight: 600;
}

.section-heading > span {
  color: #6c757d;
  font-size: 0.75rem;
}

.resource-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  align-items: start;
  gap: 1.25rem;
}

.memory-panel {
  grid-column: 2;
  grid-row: 1 / span 2;
}

.server-panel {
  grid-column: 1;
}

.metric-panel,
.redis-details :deep(.card) {
  min-width: 0;
  border: 1px solid #e2e8f0;
  border-radius: 0.75rem;
  background: #fff;
  box-shadow:
    0 -1px 4px rgba(0, 0, 0, 0.025),
    0 2px 4px rgba(0, 0, 0, 0.03),
    0 0 2px rgba(0, 0, 0, 0.018);
}

.panel-heading {
  padding: 1rem 1.25rem;
  border-bottom: 1px solid #edf0f3;
  border-radius: 0.75rem 0.75rem 0 0;
  background: #f8f9fb;
}

.panel-heading h6 {
  margin: 0;
  font-size: 0.875rem;
  font-weight: 600;
}

.panel-heading p {
  margin: 0.25rem 0 0;
  color: #6c757d;
  font-size: 0.75rem;
}

.metric-list {
  margin: 0;
}

.metric-row {
  display: grid;
  grid-template-columns: minmax(0, 1.7fr) minmax(0, 1fr);
  align-items: baseline;
  gap: 1rem;
  padding: 0.75rem 1.25rem;
  border-bottom: 1px solid #edf0f3;
}

.metric-row:last-child {
  border-bottom: 0;
}

.metric-row dt {
  color: #64748b;
  font-size: 0.8125rem;
  font-weight: 400;
  overflow-wrap: anywhere;
}

.metric-row dd {
  margin: 0;
  text-align: right;
  font-size: 0.875rem;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}

.activity-heading {
  margin-top: 1.75rem;
}

.redis-details {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  align-items: start;
  gap: 1.25rem;
}

.detail-stack {
  display: flex;
  flex-direction: column;
  min-width: 0;
  gap: 1.25rem;
}

.redis-details :deep(.card-header) {
  padding: 1rem 1.25rem;
  border-bottom: 1px solid #edf0f3;
  border-radius: calc(0.75rem - 1px) calc(0.75rem - 1px) 0 0;
  background-color: #f8f9fb !important;
  color: var(--bs-body-color) !important;
  font-size: 0.875rem;
  font-weight: 600;
  text-align: left;
}

.redis-details :deep(.p-015) {
  display: grid;
  grid-template-columns: minmax(0, 1.5fr) minmax(0, 1fr);
  align-items: baseline;
  gap: 0.75rem;
  margin: 0 !important;
  padding: 0.75rem 1.25rem;
  border-bottom: 1px solid #edf0f3;
  font-size: 0.8125rem;
}

.redis-details :deep(.p-015:last-child) {
  border-bottom: 0;
}

.redis-details :deep(.p-015 label) {
  width: auto;
  padding: 0;
  color: #64748b;
  font-size: 0.8125rem;
  font-weight: 400;
}

.redis-details :deep(.p-015 > div) {
  width: auto;
  padding: 0;
  text-align: right;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}

.redis-details :deep(.table-responsive) {
  border-radius: 0 0 calc(0.75rem - 1px) calc(0.75rem - 1px);
}

.redis-details :deep(.table) {
  --bs-table-border-color: #edf0f3;
  --bs-table-striped-bg: transparent;
  --bs-table-hover-bg: rgba(13, 110, 253, 0.035);
  width: 100%;
  margin: 0;
  table-layout: auto !important;
  font-size: 0.8125rem;
}

.redis-details :deep(.table thead) {
  --bs-table-bg: #f8f9fb;
  --bs-table-color: #64748b;
}

.redis-details :deep(.table thead th) {
  width: auto;
  padding: 0.625rem 0.75rem;
  font-size: 0.75rem;
  font-weight: 600;
  vertical-align: middle;
}

.redis-details :deep(.table tbody td) {
  padding: 0.75rem;
  vertical-align: middle;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}

.redis-details :deep(.table tbody tr:last-child > *) {
  border-bottom-width: 0;
}

.redis-details :deep(.table th:first-child),
.redis-details :deep(.table td:first-child) {
  padding-left: 1.25rem;
}

.redis-details :deep(.table th:last-child),
.redis-details :deep(.table td:last-child) {
  padding-right: 1.25rem;
}

@media (max-width: 1399.98px) {
  .redis-details {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .detail-stack-stats {
    grid-column: 1 / -1;
  }

  .detail-stack-stats :deep(.card) {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .detail-stack-stats :deep(.card-header) {
    grid-column: 1 / -1;
  }
}

@media (max-width: 991.98px) {
  .resource-grid,
  .redis-details {
    grid-template-columns: minmax(0, 1fr);
  }

  .memory-panel,
  .server-panel {
    grid-column: auto;
    grid-row: auto;
  }

  .summary-metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .summary-metric:nth-child(3) {
    padding-left: 0;
    border-left: 0;
  }
}

@media (max-width: 575.98px) {
  .redis-page-header,
  .section-heading {
    align-items: flex-start;
    flex-direction: column;
    gap: 0.5rem;
  }

  .redis-summary {
    padding: 1rem;
  }

  .summary-metrics {
    gap: 1rem;
  }

  .summary-metric {
    padding-left: 1rem;
  }

  .summary-metric dd {
    font-size: 1.125rem;
  }

  .detail-stack-stats :deep(.card) {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (prefers-reduced-motion: reduce) {
  .redis {
    transition: none;
  }
}
</style>
