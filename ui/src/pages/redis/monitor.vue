<template>
  <div class="redis-monitor container-fluid">
    <header class="monitor-page-header">
      <div>
        <h5>{{ $t('ui.redisMonitor') }}</h5>
        <p>{{ $t('ui.inspectRedisCommandsAsTheyArriveFromTheMonitor') }}</p>
      </div>
      <span class="page-context">{{ $t('ui.infrastructureMonitor') }}</span>
    </header>

    <section class="monitor-panel" aria-labelledby="monitor-title">
      <header class="monitor-panel-header">
        <div>
          <h6 id="monitor-title">{{ $t('ui.commandStream') }}</h6>
          <p>{{ $t('ui.rawCommandOutputInArrivalOrder') }}</p>
        </div>
        <span class="command-count">{{ commands.length }} <span>{{ $t('ui.received') }}</span></span>
      </header>
      <ul class="monitor-output" id="monitor" tabindex="0" :aria-label="$t('ui.redisMonitorOutput')">
        <li v-if="commands.length === 0" class="monitor-empty">
          <span class="empty-icon" aria-hidden="true">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
              <path d="m5 8 4 4-4 4M12 16h7"/>
              <rect x="2" y="3" width="20" height="18" rx="3"/>
            </svg>
          </span>
          <span class="empty-title">{{ $t('ui.waitingForMonitorOutput') }}</span>
          <span class="empty-description">{{ $t('ui.commandsWillAppearHereAsTheyAreReceived') }}</span>
        </li>
        <li v-for="(v,k) in commands " :key="k" class="command-row"><code class="command-text">{{v}}</code></li>
      </ul>
      <footer class="monitor-panel-footer">
        <span>{{ $t('ui.commandOutput') }}</span>
        <span>{{ $t('ui.autoScrollsAsCommandsArrive') }}</span>
      </footer>
    </section>
    <LoginModal :id="loginId" ref="loginModal"/>
  </div>
</template>

<script setup>

import { ref,reactive,onMounted,onUnmounted,toRefs } from "vue";
import { useRouter } from 'vueRouter';
import LoginModal from "../components/loginModal.vue";

let info = reactive({
  sseMonitor:null,
  commands:[]
});

const [loginId,loginModal] = [ref("staticBackdrop"),ref("loginModal")];

const useRe = useRouter();

const monitorStream = sseApi.CreateScope();
function monitorSSEConnect() {
  info.sseMonitor = monitorStream.Connect("redis/monitor/stream", {
    event: "redis_monitor",
    onEvent: (res) => {
      let body = JSON.parse(res.data);
      if (body.code === "1004"){
        loginModal.value.error(new Error(body.msg));
          monitorStream.Stop();
          return
        }

        info.commands.push(body.data);
        let div = document.getElementById("monitor");
        div.scrollTop = div.scrollHeight;
    },
    onError: () => { monitorStream.Retry(monitorSSEConnect, 3000); }
  });
}

onMounted(async ()=>{

  monitorSSEConnect();

})

onUnmounted(()=>{
  monitorStream.Stop();
  info.commands = [];
})
const {commands} = toRefs(info);
</script>

<style scoped>
.redis-monitor {
  padding: 0;
  transition: opacity 0.5s ease;
  opacity: 1;
}

.monitor-page-header,
.monitor-panel-header,
.monitor-panel-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
}

.monitor-page-header {
  margin-bottom: 1.5rem;
}

.monitor-page-header h5 {
  margin: 0 0 0.375rem;
  font-size: 1.25rem;
  font-weight: 600;
}

.monitor-page-header p {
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

.monitor-panel {
  min-width: 0;
  border: 1px solid #e2e8f0;
  border-radius: 0.75rem;
  background: #fff;
  box-shadow:
    0 -1px 4px rgba(0, 0, 0, 0.025),
    0 2px 4px rgba(0, 0, 0, 0.03),
    0 0 2px rgba(0, 0, 0, 0.018);
}

.monitor-panel-header {
  padding: 1rem 1.25rem;
  border-bottom: 1px solid #edf0f3;
  border-radius: calc(0.75rem - 1px) calc(0.75rem - 1px) 0 0;
  background: #f8f9fb;
}

.monitor-panel-header h6 {
  margin: 0;
  font-size: 0.875rem;
  font-weight: 600;
}

.monitor-panel-header p {
  margin: 0.25rem 0 0;
  color: #6c757d;
  font-size: 0.75rem;
}

.command-count {
  flex-shrink: 0;
  padding: 0.25rem 0.625rem;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  background: #fff;
  color: #475569;
  font-size: 0.75rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.command-count > span {
  margin-left: 0.125rem;
  color: #64748b;
  font-weight: 400;
}

.monitor-output {
  height: clamp(320px, 60vh, 640px);
  margin: 0;
  padding: 0;
  overflow-y: auto;
  list-style: none;
  counter-reset: monitor-line;
  scrollbar-width: thin;
  scrollbar-color: #cbd5e1 #f8f9fb;
}

.monitor-output:focus-visible {
  outline: 2px solid #93c5fd;
  outline-offset: -2px;
}

.command-row {
  display: flex;
  align-items: baseline;
  gap: 1rem;
  padding: 0.75rem 1.25rem;
  border-bottom: 1px solid #edf0f3;
  counter-increment: monitor-line;
}

.command-row::before {
  content: counter(monitor-line);
  flex: 0 0 3ch;
  color: #94a3b8;
  font-family: var(--bs-font-monospace);
  font-size: 0.75rem;
  text-align: right;
  user-select: none;
}

.command-row:last-child {
  border-bottom: 0;
}

.command-row:hover {
  background: rgba(13, 110, 253, 0.035);
}

.command-text {
  flex: 1;
  min-width: 0;
  color: #475569;
  font-family: var(--bs-font-monospace);
  font-size: 0.8125rem;
  line-height: 1.7;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.monitor-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  min-height: 100%;
  padding: 2rem 1rem;
  color: #6c757d;
  text-align: center;
}

.empty-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  margin-bottom: 0.25rem;
  border: 1px solid #e2e8f0;
  border-radius: 12px;
  background: #f8f9fb;
  color: #64748b;
}

.empty-title {
  color: #475569;
  font-size: 0.875rem;
  font-weight: 500;
}

.empty-description {
  font-size: 0.75rem;
}

.monitor-panel-footer {
  flex-wrap: wrap;
  padding: 0.75rem 1.25rem;
  border-top: 1px solid #edf0f3;
  color: #6c757d;
  font-size: 0.75rem;
}

@media (max-width: 575.98px) {
  .monitor-page-header {
    align-items: flex-start;
    flex-direction: column;
    gap: 0.5rem;
  }

  .monitor-panel-header {
    align-items: flex-start;
    flex-wrap: wrap;
    padding: 1rem;
  }

  .command-row {
    gap: 0.625rem;
    padding: 0.75rem;
  }

  .monitor-panel-footer {
    gap: 0.375rem;
    padding: 0.75rem 1rem;
  }
}

@media (prefers-reduced-motion: reduce) {
  .redis-monitor {
    transition: none;
  }
}
</style>
