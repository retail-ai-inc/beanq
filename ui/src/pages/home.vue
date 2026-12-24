<template>
  <div class="home" ref="homeEle">
    <!-- Header -->
    <div class="row justify-content-between align-items-center mb-2">
      <div class="col-auto">
        <h5 class="mb-0 text-muted">{{ $t('ui.queueOverview') }}</h5>
      </div>
      <div class="col-auto d-flex align-items-center gap-2">
        <span class="badge rounded-pill text-bg-success status-badge" v-if="connOk">
          <span class="status-dot"></span> {{ $t('ui.live') }}
        </span>
        <span class="badge rounded-pill text-bg-secondary status-badge" v-else>
          <span class="status-dot bg-secondary"></span> {{ $t('ui.connecting') }}
        </span>
        <span class="text-muted small" v-if="lastUpdate">{{ $t('labels.updatedAt', {time: new Date(lastUpdate).toLocaleTimeString($uiLocale())}) }}</span>
        <select
          class="form-select form-select-sm"
          style="width: auto; min-width: 7rem"
          :aria-label="$t('ui.duration')"
          v-model="execTime"
        >
          <option value="5m">{{ $t('ui.fiveMinutes') }}</option>
          <option value="10m">{{ $t('ui.tenMinutes') }}</option>
          <option value="30m">{{ $t('ui.thirtyMinutes') }}</option>
          <option value="6h">{{ $t('ui.sixHours') }}</option>
          <option value="12h">{{ $t('ui.twelveHours') }}</option>
          <option value="24h">{{ $t('ui.twentyFourHours') }}</option>
        </select>
        <button class="btn btn-sm btn-outline-primary" type="button" @click="refreshTotals" :disabled="refreshing">
          {{ refreshing ? '…' : $t('labels.refresh') }}
        </button>
      </div>
    </div>

    <!-- Primary KPIs (minimal set) -->
    <div class="row g-3 mb-3">
      <div class="col-6 col-md-4 col-xl-2" v-for="kpi in primaryKpis" :key="kpi.key">
        <div class="card kpi-card h-100 queue-card" :class="kpi.tone">
          <div class="card-body py-3">
            <div class="kpi-label text-muted small">{{ kpi.label }}</div>
            <div class="kpi-value" :class="kpi.valueClass">
              <router-link v-if="kpi.to" :to="kpi.to" class="text-decoration-none kpi-link">
                {{ kpi.display }}
              </router-link>
              <span v-else>{{ kpi.display }}</span>
            </div>
            <div class="kpi-sub text-muted small" v-if="kpi.sub">{{ kpi.sub }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Main chart: produce / consume -->
    <div class="card queue-card mb-3">
      <div class="card-body p-2">
        <div class="chart-h">
          <v-chart class="chart" ref="line1" :option="queuedMessagesOption" autoresize />
        </div>
      </div>
    </div>

    <!-- Queue status -->
    <div class="card queue-card mb-3">
      <div class="card-body">
        <div class="d-flex flex-wrap justify-content-between align-items-center mb-3 gap-2">
          <h6 class="mb-0">{{ $t('ui.queueStatus') }}</h6>
          <div class="btn-group btn-group-sm" role="group">
            <button
              v-for="tab in typeTabs"
              :key="tab.value"
              type="button"
              class="btn"
              :class="typeFilter === tab.value ? 'btn-primary' : 'btn-outline-secondary'"
              @click="typeFilter = tab.value"
            >
              {{ tab.label }}
            </button>
          </div>
        </div>
        <div class="table-responsive">
          <table class="table table-hover align-middle mb-0">
            <thead class="table-light">
              <tr>
                <th>{{ $t('ui.channelTopic') }}</th>
                <th>{{ $t('ui.type') }}</th>
                <th>{{ $t('ui.state') }}</th>
                <th>{{ $t('ui.backlog') }}</th>
                <th>{{ $t('ui.partitions') }}</th>
                <th>{{ $t('ui.idleS') }}</th>
                <th>{{ $t('ui.ageRisk') }}</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="filteredQueueRows.length === 0">
                <td colspan="8" class="text-muted text-center py-4">{{ $t('ui.noQueueData') }}</td>
              </tr>
              <tr v-for="(row, idx) in filteredQueueRows" :key="idx">
                <td>
                  <strong>{{ row.channel }}</strong>
                  <span class="text-muted"> / {{ row.topic }}</span>
                </td>
                <td>
                  <span class="badge type-badge" :class="'type-' + row.mood">{{ $uiText(row.mood) }}</span>
                </td>
                <td :class="row.state === 'Run' ? 'text-success' : 'text-danger'">{{ $uiText(row.state) }}</td>
                <td>
                  <span :class="row.size > 1000 ? 'text-danger fw-semibold' : row.size > 100 ? 'text-warning' : ''">
                    {{ formatNum(row.size) }}
                  </span>
                </td>
                <td>{{ row.partitions || "—" }}</td>
                <td>
                  <span :class="row.idle > 300 ? 'text-danger' : row.idle > 60 ? 'text-warning' : ''">
                    {{ row.idle }}
                  </span>
                </td>
                <td>
                  <span class="badge" :class="ageRiskClass(row)">{{ ageRiskLabel(row) }}</span>
                </td>
                <td class="text-end">
                  <router-link
                    class="btn btn-sm btn-outline-primary"
                    :to="'/admin/queue/detail/' + row.channel + ':' + row.topic"
                  >
                    {{ $t('ui.detail') }}
                  </router-link>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="mt-2 text-end" v-if="queueFlat.length > 0">
          <router-link to="/admin/queue" class="small">{{ $t('ui.viewAllQueues') }}</router-link>
        </div>
      </div>
    </div>

    <!-- DLQ + health -->
    <div class="row g-3 mb-3">
      <div class="col-lg-6">
        <div class="card queue-card h-100">
          <div class="card-body">
            <div class="d-flex justify-content-between align-items-center mb-2">
              <h6 class="mb-0">{{ $t('ui.recentDeadLettersDLQ') }}</h6>
              <router-link to="/admin/log/dlq" class="small">{{ $t('ui.all') }}</router-link>
            </div>
            <div class="table-responsive">
              <table class="table table-hover align-middle mb-0">
                <thead class="table-light">
                  <tr>
                    <th>{{ $t('ui.id') }}</th>
                    <th>{{ $t('ui.topic') }}</th>
                    <th>{{ $t('ui.status') }}</th>
                    <th>{{ $t('ui.time') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-if="dlqRows.length === 0">
                    <td colspan="4" class="text-muted text-center py-3">{{ $t('ui.noDeadLetters') }}</td>
                  </tr>
                  <tr v-for="(d, i) in dlqRows" :key="i">
                    <td><code class="small">{{ shortId(d.id) }}</code></td>
                    <td class="small">{{ d.topicName || d.topic || "—" }}</td>
                    <td><span class="badge text-bg-danger">{{ $uiText(d.status || 'failed') }}</span></td>
                    <td class="text-muted small">{{ formatTime(d.addTime || d.createdAt || d.time) }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
      <div class="col-lg-6">
        <div class="card queue-card h-100">
          <div class="card-body">
            <h6 class="mb-2">{{ $t('ui.systemHealth') }}</h6>
            <div class="table-responsive">
              <table class="table table-hover align-middle mb-0">
                <thead class="table-light">
                  <tr>
                    <th>{{ $t('ui.component') }}</th>
                    <th>{{ $t('ui.status') }}</th>
                    <th>{{ $t('ui.detail') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="(h, i) in healthRows" :key="i">
                    <td>{{ h.name }}</td>
                    <td>
                      <span class="badge" :class="h.ok ? 'text-bg-success' : 'text-bg-warning'">
                        {{ $t(h.ok ? 'labels.healthy' : 'labels.attention') }}
                      </span>
                    </td>
                    <td class="text-muted small">{{ h.detail }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Advanced metrics -->
    <div class="card queue-card mb-3">
      <div class="card-body">
        <div class="d-flex flex-wrap justify-content-between align-items-center mb-3 gap-2">
          <h6 class="mb-0">
            {{ $t('ui.advancedMetrics') }}
            <span class="badge text-bg-success ms-2">{{ $t('ui.liveBadge') }}</span>
          </h6>
          <span class="text-muted small">{{ $t('ui.consumerGroupsLatencySequenceDelay') }}</span>
        </div>
        <div class="row g-3 mb-3">
          <div class="col-4"><div class="card kpi-card"><div class="card-body py-2"><div class="small text-muted">{{ $t('ui.publishedCurrentMinute') }}</div><div class="kpi-value">{{ formatNum(liveMinuteMetrics.published) }}</div></div></div></div>
          <div class="col-4"><div class="card kpi-card"><div class="card-body py-2"><div class="small text-muted">{{ $t('ui.succeededCurrentMinute') }}</div><div class="kpi-value text-success">{{ formatNum(liveMinuteMetrics.success) }}</div></div></div></div>
          <div class="col-4"><div class="card kpi-card"><div class="card-body py-2"><div class="small text-muted">{{ $t('ui.failedCurrentMinute') }}</div><div class="kpi-value" :class="liveMinuteMetrics.failed ? 'text-danger' : ''">{{ formatNum(liveMinuteMetrics.failed) }}</div></div></div></div>
        </div>
        <div class="row g-3 mb-3">
          <div class="col-6 col-md-4 col-xl-2" v-for="kpi in advancedMetricCards" :key="kpi.key">
            <div class="card kpi-card h-100 queue-card metric-card" :class="kpi.tone">
              <div class="card-body py-3">
                <div class="kpi-label text-muted small">{{ kpi.label }}</div>
                <div class="kpi-value" :class="kpi.valueClass">{{ kpi.display }}</div>
                <div class="kpi-sub text-muted small" v-if="kpi.sub">{{ kpi.sub }}</div>
              </div>
            </div>
          </div>
        </div>
        <div class="row g-3">
          <div class="col-lg-6">
            <h6 class="small text-muted mb-2">{{ $t('ui.latencyP50P95P99') }}</h6>
            <div class="chart-h-sm">
              <v-chart class="chart" ref="latencyChart" :option="latencyOption" autoresize />
            </div>
          </div>
          <div class="col-lg-6">
            <h6 class="small text-muted mb-2">{{ $t('ui.consumerGroups') }}</h6>
            <div class="table-responsive">
              <table class="table table-hover align-middle mb-0">
                <thead class="table-light">
                  <tr>
                    <th>{{ $t('ui.group') }}</th>
                    <th>{{ $t('ui.members') }}</th>
                    <th>{{ $t('ui.lag') }}</th>
                    <th>{{ $t('ui.pending') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-if="metricsLoading"><td colspan="4" class="text-muted text-center">{{ $t('ui.loading64') }}</td></tr>
                  <tr v-else-if="consumerGroups.length === 0"><td colspan="4" class="text-muted text-center py-4">{{ $t('ui.noConsumerGroupDataInTheSelectedWindow') }}</td></tr>
                  <tr v-for="(r, i) in consumerGroups" :key="i">
                    <td class="small">{{ r.group }}</td>
                    <td>{{ r.members }}</td>
                    <td :class="r.lag > 1000 ? 'text-danger fw-semibold' : ''">{{ formatNum(r.lag) }}</td>
                    <td>{{ r.pending }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
        <div class="row g-3 mt-1">
          <div class="col-lg-6">
            <h6 class="small text-muted mb-2">{{ $t('ui.hotSequenceOrderKeys') }}</h6>
            <div class="table-responsive">
              <table class="table table-hover align-middle mb-0">
                <thead class="table-light">
                  <tr>
                    <th>{{ $t('ui.orderkey') }}</th>
                    <th>{{ $t('ui.queue') }}</th>
                    <th>{{ $t('ui.listLen') }}</th>
                    <th>{{ $t('ui.status') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-if="sequenceHotkeys.length === 0"><td colspan="4" class="text-muted text-center py-4">{{ $t('ui.noSequenceOrderKeysWithBacklog') }}</td></tr>
                  <tr v-for="(r, i) in sequenceHotkeys" :key="i">
                    <td><code class="small">{{ r.orderKey }}</code></td>
                    <td class="small"><strong>{{ r.channel }}</strong> / {{ r.topic }}</td>
                    <td :class="r.listLen > 50 ? 'text-danger fw-semibold' : ''">{{ r.listLen }}</td>
                    <td>
                      <span class="badge" :class="r.ok ? 'text-bg-success' : 'text-bg-warning'">
                        {{ $t(r.ok ? 'labels.ok' : 'labels.blocked') }}
                      </span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
          <div class="col-lg-6">
            <h6 class="small text-muted mb-2">{{ $t('ui.delayPromoteLag') }}</h6>
            <div class="table-responsive">
              <table class="table table-hover align-middle mb-0">
                <thead class="table-light">
                  <tr>
                    <th>{{ $t('ui.channelTopic') }}</th>
                    <th>{{ $t('ui.due') }}</th>
                    <th>{{ $t('ui.promoteLag') }}</th>
                    <th>{{ $t('ui.p99') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-if="delayPromoteRows.length === 0"><td colspan="4" class="text-muted text-center py-4">{{ $t('ui.noDelayQueuesInTheSelectedWindow') }}</td></tr>
                  <tr v-for="(r, i) in delayPromoteRows" :key="i">
                    <td class="small"><strong>{{ r.channel }}</strong> / {{ r.topic }}</td>
                    <td>{{ r.dueWaiting }}</td>
                    <td :class="r.promoteLagMs > 5000 ? 'text-danger' : ''">{{ $t('ui.valueMs', { value0: r.promoteLagMs }) }}</td>
                    <td>{{ $t('ui.valueMs', { value0: r.p99LagMs }) }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Nodes / infrastructure (Pod CPU & memory) — collapsed -->
    <div class="card queue-card mb-3">
      <div class="card-header bg-white border-0 d-flex justify-content-between align-items-center py-2">
        <button
          class="btn btn-link text-decoration-none text-dark p-0 fw-semibold"
          type="button"
          @click="showNodes = !showNodes"
        >
          <span class="me-1">{{ showNodes ? "▾" : "▸" }}</span>
          {{ $t('ui.nodesInfrastructure') }}
        </button>
        <span class="text-muted small">
          {{ $t('ui.hostSummary', { value0: pods.length }) }}
        </span>
      </div>
      <div class="card-body pt-0" v-show="showNodes">
        <div v-if="pods.length === 0" class="text-muted small py-3 text-center">
          {{ $t('ui.noPodHeartbeat') }}
        </div>
        <div v-for="(item, index) in pods" :key="index" class="mb-3" :class="{ 'mb-0': index === pods.length - 1 }">
          <div class="fw-semibold mb-2">{{ item.hostName }}</div>
          <div class="table-responsive">
            <table class="table table-hover align-middle mb-0">
              <thead class="table-light">
                <tr>
                  <th>{{ $t('ui.cpuTotal') }}</th>
                  <th>{{ $t('ui.cpuPercent') }}</th>
                  <th>{{ $t('ui.memoryTotal') }}</th>
                  <th>{{ $t('ui.memoryPercent') }}</th>
                  <th>{{ $t('ui.memoryUsed') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td>{{ item.cpuCount }}</td>
                  <td>{{ item.cpuPercent }}(%)</td>
                  <td>{{ $t('ui.valueGB', { value0: item.memoryTotal }) }}</td>
                  <td>{{ item.memoryPercent }}(%)</td>
                  <td>{{ $t('ui.valueMB', { value0: item.memoryUsed }) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>

    <LoginModal :id="loginId" ref="loginModal" />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch, nextTick } from "vue";
import { useRouter } from "vueRouter";
import LoginModal from "./components/loginModal.vue";

const [line1, useR, homeEle] = [ref(null), useRouter(), ref(null)];
const latencyChart = ref(null);
let resizePending = false;
const [loginId, loginModal] = [ref("staticBackdrop"), ref("loginModal")];
const [execTime, sseUrl] = [ref("5m"), ref("")];

let [queuedMessagesOption, nodeId, sse, resizeObserver, pods] = [
  ref({}),
  ref(""),
  ref(null),
  null,
  ref([]),
];

const [queues, queuesCount] = [ref([]), ref(0)];
const connOk = ref(false);
const lastUpdate = ref("");
const refreshing = ref(false);
const showNodes = ref(false);

const totals = ref({
  queue_total: 0,
  fail_count: 0,
  success_count: 0,
  db_size: 0,
  num_cpu: 0,
});
const queueFlat = ref([]);
const scheduleRows = ref([]);
const dlqRows = ref([]);
const typeFilter = ref("all");
const typeTabs = computed(() => [
  { value: "all", label: uiT("labels.all") },
  { value: "normal", label: uiT("ui.normal") },
  { value: "delay", label: uiT("ui.delay") },
  { value: "sequence", label: uiT("ui.sequential") },
]);

const liveReady = ref(0);
const livePending = ref(0);
const liveTotal = ref(0);

const prevFailCount = ref(null);
const prevFailAt = ref(null);
const dlqRatePerMin = ref(0);

// Mock advanced metrics (not exposed by current APIs)
// Advanced metrics are not available from the current backend contract.
// Keep the section disabled until the real metrics endpoint is deployed;
// never present randomized values as production data.
const advancedMetrics = ref({ e2eLatencyP50Sec: null, e2eLatencyP95Sec: null, e2eLatencyP99Sec: null, lagTotal: null, oldestAgeSec: null, retryRate: null });
const sequenceHotkeys = ref([]);
const consumerGroups = ref([]);
const metricsLoading = ref(false);
const liveMinuteMetrics = ref({ published: 0, success: 0, failed: 0 });
const delayPromoteRows = ref([]);
const latencyOption = ref({});
const latencySnapshot = ref(null);

const successRate = computed(() => {
  const s = Number(totals.value.success_count) || 0;
  const f = Number(totals.value.fail_count) || 0;
  const t = s + f;
  if (t === 0) return "—";
  return ((s / t) * 100).toFixed(1) + "%";
});

const totalBacklog = computed(() =>
  queueFlat.value.reduce((sum, r) => sum + (Number(r.size) || 0), 0)
);

const scheduledTotal = computed(() =>
  scheduleRows.value.reduce((sum, r) => sum + (Number(r.size) || 0), 0)
);

const maxIdle = computed(() => {
  if (!queueFlat.value.length) return 0;
  return Math.max(...queueFlat.value.map((r) => Number(r.idle) || 0));
});

/** Single primary KPI row — no duplicate success/backlog cards */
const primaryKpis = computed(() => {
  const pending = livePending.value;
  const ready = liveReady.value || totalBacklog.value;
  const consumerCount = pods.value?.length || 0;
  const fail = Number(totals.value.fail_count) || 0;
  const sched = scheduledTotal.value;
  const rate = successRate.value;

  return [
    {
      key: "pending",
      label: uiT("ui.pending"),
      display: formatNum(pending),
      sub: uiT("labels.unacked"),
      tone: pending > 1000 ? "kpi-danger" : pending > 100 ? "kpi-warning" : "kpi-primary",
      valueClass: pending > 1000 ? "text-danger" : "",
    },
    {
      key: "backlog",
      label: uiT("ui.backlog"),
      display: formatNum(ready),
      sub: uiT("labels.readyLength"),
      to: "/admin/queue",
      tone: ready > 5000 ? "kpi-danger" : ready > 500 ? "kpi-warning" : "kpi-info",
      valueClass: ready > 5000 ? "text-danger" : "",
    },
    {
      key: "consumers",
      label: uiT("labels.consumers"),
      display: String(consumerCount),
      sub: consumerCount === 0 ? uiT("labels.noneOnline") : uiT("labels.podsReporting"),
      tone: consumerCount === 0 ? "kpi-danger" : "kpi-secondary",
      valueClass: consumerCount === 0 ? "text-danger" : "",
    },
    {
      key: "successRate",
      label: uiT("labels.successRate"),
      display: rate,
      sub: uiT("labels.successFormula"),
      to: "/admin/log/event?status=success",
      tone: "kpi-success",
    },
    {
      key: "failed",
      label: uiT("labels.failedDlq"),
      display: formatNum(fail),
      sub: dlqRatePerMin.value > 0 ? uiT("labels.approxPerMinute", {count: dlqRatePerMin.value.toFixed(1)}) : uiT("labels.mongoFailed"),
      to: "/admin/log/event?status=failed",
      tone: fail > 0 ? "kpi-danger" : "kpi-secondary",
      valueClass: fail > 0 ? "text-danger" : "",
    },
    {
      key: "scheduled",
      label: uiT("labels.scheduled"),
      display: formatNum(sched),
      sub: uiT("labels.delayStreams"),
      to: "/admin/schedule",
      tone: "kpi-warning",
    },
  ];
});

const advancedMetricCards = computed(() => {
  const m = advancedMetrics.value;
  return [
    {
      key: "e2eP99",
      label: uiT("labels.e2eLatency"),
      display: m.e2eLatencyP99Sec == null ? "—" : m.e2eLatencyP99Sec + " s",
      sub: `P50 ${m.e2eLatencyP50Sec ?? "—"} · P95 ${m.e2eLatencyP95Sec ?? "—"}`,
      tone: m.e2eLatencyP99Sec > 1 ? "kpi-danger" : m.e2eLatencyP99Sec > 0.3 ? "kpi-warning" : "kpi-info",
      valueClass: m.e2eLatencyP99Sec > 1 ? "text-danger" : "",
    },
    {
      key: "lag",
      label: uiT("labels.consumerLag"),
      display: m.lagTotal == null ? "—" : formatNum(m.lagTotal),
      sub: uiT("labels.lastAck"),
      tone: m.lagTotal > 10000 ? "kpi-danger" : m.lagTotal > 1000 ? "kpi-warning" : "kpi-success",
    },
    {
      key: "oldest",
      label: uiT("labels.oldestAge"),
      display: m.oldestAgeSec == null ? "—" : m.oldestAgeSec + " s",
      sub: uiT("labels.maxUnackedAge"),
      tone: m.oldestAgeSec > 300 ? "kpi-danger" : m.oldestAgeSec > 60 ? "kpi-warning" : "kpi-secondary",
    },
    {
      key: "retry",
      label: uiT("labels.retryRate"),
      display: m.retryRate == null ? "—" : uiT("labels.perMinute", {count: m.retryRate}),
      sub: uiT("labels.redelivery"),
      tone: m.retryRate > 50 ? "kpi-danger" : "kpi-warning",
    },
  ];
});

const filteredQueueRows = computed(() => {
  let rows =
    typeFilter.value === "all"
      ? queueFlat.value
      : queueFlat.value.filter((r) => r.mood === typeFilter.value);
  return [...rows].sort((a, b) => (b.size || 0) - (a.size || 0));
});

const healthRows = computed(() => {
  const podN = pods.value?.length || 0;
  const pendingHigh = livePending.value > 1000;
  const idleHigh = maxIdle.value > 300;
  const fail = Number(totals.value.fail_count) || 0;
  console.log(connOk.value)
  return [
    {
      name: uiT("labels.dashboardSse"),
      ok: connOk.value,
      detail: connOk.value ? uiT("labels.streamDuration", {duration: durationLabel(execTime.value)}) : uiT("labels.reconnecting"),
    },
    {
      name: uiT("labels.consumers"),
      ok: podN > 0,
      detail: podN > 0 ? uiT("labels.instances", {count: podN}) : uiT("ui.noPodHeartbeat"),
    },
    {
      name: uiT("ui.pending"),
      ok: !pendingHigh,
      detail: uiT("labels.pendingCount", {count: formatNum(livePending.value)}),
    },
    {
      name: uiT("labels.messageAge"),
      ok: !idleHigh,
      detail: uiT("labels.maxIdle", {count: maxIdle.value}),
    },
    {
      name: uiT("ui.deadLetters"),
      ok: fail < 100,
      detail:
        fail > 0
          ? uiT("labels.failureRate", {count: formatNum(fail), rate: dlqRatePerMin.value.toFixed(1)})
          : uiT("labels.noFailures"),
    },
  ];
});

function formatNum(n) {
  const v = Number(n);
  if (!Number.isFinite(v)) return "—";
  return v.toLocaleString(uiLocale());
}

function shortId(id) {
  if (!id) return "—";
  const s = String(id);
  return s.length > 12 ? s.slice(0, 8) + "…" : s;
}

function formatTime(t) {
  if (!t) return "—";
  try {
    const d = new Date(t);
    if (Number.isNaN(d.getTime())) return String(t);
    return d.toLocaleString(uiLocale());
  } catch {
    return String(t);
  }
}

function ageRiskClass(row) {
  const idle = Number(row.idle) || 0;
  const size = Number(row.size) || 0;
  if (size > 0 && idle > 300) return "text-bg-danger";
  if (size > 0 && idle > 60) return "text-bg-warning";
  if (size > 1000) return "text-bg-warning";
  return "text-bg-success";
}

function ageRiskLabel(row) {
  const idle = Number(row.idle) || 0;
  const size = Number(row.size) || 0;
  if (size > 0 && idle > 300) return uiT("labels.stale");
  if (size > 0 && idle > 60) return uiT("labels.aging");
  if (size > 1000) return uiT("labels.heavy");
  return uiT("labels.ok");
}

function normalizeMood(raw) {
  const s = String(raw || "")
    .toLowerCase()
    .replace(/_stream$/, "")
    .replace(/-queue$/, "");
  if (s.includes("delay")) return "delay";
  if (s.includes("sequence") || s.includes("sequential")) return "sequence";
  return "normal";
}

function moodLabel(m) {
  if (m === "delay") return uiT("ui.delay");
  if (m === "sequence") return uiT("ui.sequential");
  return uiT("ui.normal");
}

function buildProduceConsumeTrendOption(values, duration) {
  const list = (Array.isArray(values) ? values : []).slice(-1000);
  const xdata = [];
  const produce = [];
  const consume = [];

  list.forEach((val) => {
    // Dashboard stream v2 uses named fields. Accept v1 arrays temporarily so
    // rolling upgrades do not blank the chart.
    const point = Array.isArray(val)
      ? { streamLength: val[0], pending: val[1], ready: val[2], timestamp: val[3] }
      : val;
    if (!point || typeof point !== "object") return;
    const pending = Number(point.pending) || 0;
    const ready = Number(point.ready) || 0;
    const total = Number(point.streamLength ?? (ready + pending)) || 0;
    produce.push(point.produced != null ? Number(point.produced) : total);
    consume.push(point.consumed != null ? Number(point.consumed) : ready);
    const ts = Number(point.timestamp);
    const parsedTs = Number.isFinite(ts) ? ts : Date.parse(String(point.timestamp || ""));
    xdata.push(Number.isFinite(parsedTs) ? new Date(parsedTs < 1e12 ? parsedTs * 1000 : parsedTs).toLocaleString(uiLocale()) : "");
    liveReady.value = ready;
    livePending.value = pending;
    liveTotal.value = total;
  });

  const formatY = (v) => {
    const n = Number(v);
    if (!Number.isFinite(n)) return v;
    if (n >= 1e9) return (n / 1e9).toFixed(1) + "B";
    if (n >= 1e6) return (n / 1e6).toFixed(1) + "M";
    if (n >= 1e3) return (n / 1e3).toFixed(1) + "K";
    return String(Math.round(n));
  };

  return {
    color: ["#3b82f6", "#22c55e"],
    title: {
      text: uiT("labels.messageTrend"),
      left: 12,
      top: 8,
      textStyle: { fontSize: 14, fontWeight: 600, color: "#1e293b" },
      subtext: duration ? `(${durationLabel(duration)})` : "",
      subtextStyle: { fontSize: 11, color: "#94a3b8" },
    },
    tooltip: {
      trigger: "axis",
      backgroundColor: "rgba(255,255,255,0.96)",
      borderColor: "#e2e8f0",
      borderWidth: 1,
      textStyle: { color: "#334155", fontSize: 12 },
      axisPointer: {
        type: "line",
        lineStyle: { color: "#cbd5e1", width: 1, type: "dashed" },
      },
      formatter(params) {
        if (!params || !params.length) return "";
        let html = `<div style="font-weight:600;margin-bottom:4px">${params[0].axisValueLabel}</div>`;
        params.forEach((p) => {
          html += `<div style="display:flex;align-items:center;gap:6px;margin:2px 0">
            <span style="width:8px;height:8px;border-radius:50%;background:${p.color};display:inline-block"></span>
            <span>${p.seriesName}</span>
            <span style="margin-left:auto;font-weight:600">${formatY(p.value)}</span>
          </div>`;
        });
        return html;
      },
    },
    legend: {
      data: [
        { name: uiT("labels.produced"), icon: "circle" },
        { name: uiT("labels.consumed"), icon: "circle" },
      ],
      right: 16,
      top: 10,
      itemWidth: 8,
      itemHeight: 8,
      itemGap: 16,
      textStyle: { color: "#64748b", fontSize: 12 },
    },
    grid: { top: 52, left: 56, right: 20, bottom: 36, containLabel: true },
    xAxis: {
      type: "category",
      boundaryGap: false,
      name: uiT("ui.time"),
      nameLocation: "middle",
      nameGap: 24,
      data: xdata.length ? xdata : [uiT("labels.noSamples")],
      axisLine: { show: true, lineStyle: { color: "#cbd5e1" } },
      axisTick: { show: true },
      axisLabel: { color: "#94a3b8", fontSize: 11, hideOverlap: true, showMaxLabel: false },
      splitLine: { show: false },
    },
    yAxis: {
      type: "value",
      name: uiT("labels.messages"),
      nameLocation: "middle",
      nameGap: 42,
      axisLine: { show: true, lineStyle: { color: "#cbd5e1" } },
      axisTick: { show: true },
      axisLabel: { color: "#94a3b8", fontSize: 11, formatter: formatY },
      splitLine: { lineStyle: { color: "#f1f5f9", type: "solid" } },
    },
    dataZoom: [{ type: "inside", start: 0, end: 100, zoomOnMouseWheel: true, moveOnMouseMove: true }],
    series: [
      {
        name: uiT("labels.produced"),
        type: "line",
        smooth: true,
        symbol: "circle",
        symbolSize: 5,
        sampling: "lttb",
        lineStyle: { width: 2, color: "#3b82f6" },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: "rgba(59, 130, 246, 0.28)" },
            { offset: 1, color: "rgba(59, 130, 246, 0.02)" },
          ]),
        },
        data: produce.length ? produce : [null],
      },
      {
        name: uiT("labels.consumed"),
        type: "line",
        smooth: true,
        symbol: "circle",
        symbolSize: 6,
        z: 3,
        sampling: "lttb",
        lineStyle: { width: 2.5, color: "#16a34a", type: "dashed" },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: "rgba(34, 197, 94, 0.22)" },
            { offset: 1, color: "rgba(34, 197, 94, 0.02)" },
          ]),
        },
        data: consume.length ? consume : [null],
      },
    ],
  };
}

function buildMockLatencyOption() {
  const m = advancedMetrics.value;
  return {
    color: ["#3b82f6", "#f59e0b", "#ef4444"],
    tooltip: { trigger: "axis" },
    legend: {
      data: ["P50", "P95", "P99"],
      right: 8,
      top: 0,
      textStyle: { fontSize: 11, color: "#64748b" },
    },
    grid: { top: 28, left: 8, right: 8, bottom: 4, containLabel: true },
    xAxis: {
      type: "category",
      data: ["-25m", "-20m", "-15m", "-10m", "-5m", uiT("labels.now")],
      axisLabel: { color: "#94a3b8", fontSize: 10 },
      axisLine: { lineStyle: { color: "#e2e8f0" } },
      axisTick: { show: false },
    },
    yAxis: {
      type: "value",
      axisLabel: { color: "#94a3b8", fontSize: 10, formatter: (v) => v + "s" },
      splitLine: { lineStyle: { color: "#f1f5f9" } },
      axisLine: { show: false },
      axisTick: { show: false },
    },
    series: [
      { name: "P50", type: "line", smooth: true, symbol: "none", data: [0.038, 0.040, 0.036, 0.044, 0.041, m.e2eLatencyP50Sec] },
      { name: "P95", type: "line", smooth: true, symbol: "none", data: [0.160, 0.175, 0.150, 0.190, 0.170, m.e2eLatencyP95Sec] },
      { name: "P99", type: "line", smooth: true, symbol: "none", data: [0.580, 0.610, 0.540, 0.700, 0.640, m.e2eLatencyP99Sec] },
    ],
  };
}


function flattenQueues(data) {
  const rows = [];
  if (!data || typeof data !== "object") return rows;
  const pushRow = (d, channelFallback) => {
    const mood = normalizeMood(d.moodType || d.mood || d.type);
    rows.push({
      channel: d.channel || channelFallback || "—",
      topic: d.topic || "—",
      state: d.state || "—",
      size: d.size ?? 0,
      idle: d.idle ?? 0,
      partitions: d.partitions ?? 0,
      mood,
      moodLabel: moodLabel(mood),
    });
  };
  if (Array.isArray(data)) {
    data.forEach((d) => pushRow(d));
    return rows;
  }
  Object.keys(data).forEach((channel) => {
    const list = data[channel];
    if (!Array.isArray(list)) return;
    list.forEach((d) => pushRow(d, channel));
  });
  return rows;
}

function flattenSchedule(data) {
  const rows = [];
  if (!data || typeof data !== "object") return rows;
  if (Array.isArray(data)) {
    data.forEach((d) => {
      rows.push({
        channel: d.channel || "—",
        topic: d.topic || "—",
        size: d.size ?? 0,
        state: d.state || "—",
      });
    });
    return rows;
  }
  Object.keys(data).forEach((channel) => {
    const list = data[channel];
    if (!Array.isArray(list)) return;
    list.forEach((d) => {
      rows.push({
        channel: d.channel || channel,
        topic: d.topic || "—",
        size: d.size ?? 0,
        state: d.state || "—",
      });
    });
  });
  return rows;
}

function updateDlqRate(failCount) {
  const now = Date.now();
  const cur = Number(failCount) || 0;
  if (prevFailCount.value != null && prevFailAt.value != null) {
    const dtMin = Math.max((now - prevFailAt.value) / 60000, 1 / 60);
    const delta = Math.max(cur - prevFailCount.value, 0);
    dlqRatePerMin.value = delta / dtMin;
  }
  prevFailCount.value = cur;
  prevFailAt.value = now;
}

async function loadTotals() {
  try {
    const res = await dashboardApi.Total();
    totals.value = {
      queue_total: res?.queue_total ?? 0,
      fail_count: res?.fail_count ?? 0,
      success_count: res?.success_count ?? 0,
      db_size: res?.db_size ?? 0,
      num_cpu: res?.num_cpu ?? 0,
    };
    updateDlqRate(totals.value.fail_count);
  } catch (e) {
    if (e?.status === 401) loginModal.value?.error?.(new Error(e));
  }
}

async function loadQueues() {
  try {
    const res = await request.get("queues", { params: { page: 1, pageSize: 200 } });
    queueFlat.value = flattenQueues(res ?? {});
  } catch (e) {
    if (e?.status === 401) loginModal.value?.error?.(new Error(e));
  }
}

async function loadSchedules() {
  try {
    const res = await scheduleApi.GetSchedule(1, 100);
    const data = res?.data ?? res ?? {};
    scheduleRows.value = flattenSchedule(data);
  } catch (e) {
    scheduleRows.value = [];
  }
}

async function loadDlq() {
  try {
    const res = await dlqApi.List(1, 8, "", "", "", "");
    const list = Array.isArray(res)
      ? res
      : res?.data || res?.list || res?.items || res?.records || [];
    dlqRows.value = Array.isArray(list) ? list.slice(0, 8) : [];
  } catch (e) {
    dlqRows.value = [];
  }
}

async function loadMetrics() {
  metricsLoading.value = true;
  try {
    const res = await request.get("dashboard/metrics");
    const groups = res?.consumerGroups || res?.data?.consumerGroups || [];
    const minute = res?.minute || res?.data?.minute || {};
    const metricsData = res?.data || res || {};
    advancedMetrics.value.lagTotal = metricsData.lagTotal == null ? null : Number(metricsData.lagTotal);
    const latency = metricsData.latency || {};
    advancedMetrics.value.e2eLatencyP50Sec = latency.p50 ?? null;
    advancedMetrics.value.e2eLatencyP95Sec = latency.p95 ?? null;
    advancedMetrics.value.e2eLatencyP99Sec = latency.p99 ?? null;
    latencySnapshot.value = latency;
    updateLatencyChart();
    delayPromoteRows.value = (metricsData.delayQueues || []).map((row) => ({
      channel: row.channel, topic: row.topic, dueWaiting: row.dueWaiting, promoteLagMs: null, p99LagMs: null,
    }));
    sequenceHotkeys.value = metricsData.sequenceHotKeys || [];
    liveMinuteMetrics.value = {
      published: Number(minute.published) || 0,
      success: Number(minute.success) || 0,
      failed: Number(minute.failed) || 0,
    };
    consumerGroups.value = groups.map((g) => ({
      group: g.group || "—",
      members: Number(g.members) || 0,
      lag: g.lag == null ? 0 : Number(g.lag),
      pending: g.pending == null ? "—" : Number(g.pending),
    }));
  } catch (e) {
    consumerGroups.value = [];
    liveMinuteMetrics.value = { published: 0, success: 0, failed: 0 };
  } finally {
    metricsLoading.value = false;
  }
}

async function refreshTotals() {
  refreshing.value = true;
  try {
    await Promise.all([loadTotals(), loadQueues(), loadSchedules(), loadDlq(), loadMetrics()]);
    lastUpdate.value = Date.now();
  } finally {
    refreshing.value = false;
  }
}

function resize() {
  if (resizePending) return;
  resizePending = true;
  nextTick(() => {
    resizePending = false;
    line1.value?.resize();
    latencyChart.value?.resize();
  });
}

watch(
  () => execTime.value,
  (n) => {
    execTime.value = n;
    queues.value = [];
    sseConnect();
  }
);

const dashboardStream = sseApi.CreateScope();
function sseConnect() {
  // Each SSE session is a fresh snapshot for the selected duration. Do not
  // append points from a previous session to the new chart.
  queues.value = [];
  liveReady.value = 0;
  livePending.value = 0;
  liveTotal.value = 0;
  sseUrl.value = `dashboard/stream?duration=${execTime.value}`;
  sse.value = dashboardStream.Connect(sseUrl.value, {
    event: "dashboard",
    onOpen: () => { connOk.value = true; },
    onEvent: (res) => {
      // Some browsers do not reliably fire EventSource.onopen when the
      // authenticated stream immediately emits its first event. Receiving a
      // dashboard event is definitive proof that the SSE connection is healthy.
      connOk.value = true;
      const { code, msg, data } = JSON.parse(res.data);
      if (code === "1004") {
        loginModal.value.error(new Error(msg));
        dashboardStream.Stop();
        connOk.value = false;
        return;
      }
      if (code === "1111" && msg === "DONE") {
        // The stream sends the historical snapshot in the DONE event. Keep it
        // in the same buffer as incremental samples before rendering; otherwise
        // the chart is rebuilt from an empty array even though SSE has data.
        if (Array.isArray(data)) queues.value.push(...data);
        else if (data && typeof data === "object") queues.value.push(data);
        if (queues.value.length > 1000) {
          queues.value.splice(0, queues.value.length - 1000);
        }
        queuesCount.value = queues.value.length;
        dashboardStream.Close();
        queuedMessagesOption.value = buildProduceConsumeTrendOption(queues.value, execTime.value);
        lastUpdate.value = Date.now();
        dashboardStream.Retry(sseConnect, 3000);
        return;
      }
      if (data == null) {
        queuedMessagesOption.value = buildProduceConsumeTrendOption(queues.value, execTime.value);
      } else {
        if (Array.isArray(data)) queues.value.push(...data);
        else if (typeof data === "object") queues.value.push(data);
        // Keep only the most recent 1000 samples in the chart window.
        if (queues.value.length > 1000) {
          queues.value.splice(0, queues.value.length - 1000);
        }
        queuedMessagesOption.value = buildProduceConsumeTrendOption(queues.value, execTime.value);
      }
    },
    onError: () => { connOk.value = false; dashboardStream.Retry(sseConnect, 1500); }
  });
}

let [ssePod] = [ref(null)];
const podsStream = sseApi.CreateScope();
function getPods() {
  ssePod.value = podsStream.Connect(`dashboard/pods/stream`, {
    event: "pods",
    onEvent: (res) => {
      const { code, msg, data } = JSON.parse(res.data);
      if (code === "1004") {
        loginModal.value.error(new Error(msg));
        podsStream.Stop();
        return;
      }
      pods.value = data
        .map((item) => {
          try {
            return JSON.parse(item);
          } catch (e) {
            return undefined;
          }
        })
        .filter(
          (item) =>
            item !== undefined && item !== null && item !== "" && Object.keys(item).length !== 0
        );
    },
    onError: () => { podsStream.Retry(getPods, 1500); }
  });
}

onMounted(() => {
  queuedMessagesOption.value = buildProduceConsumeTrendOption([], execTime.value);
  latencyOption.value = {};

  resizeObserver = new ResizeObserver(resize);
  resizeObserver.observe(homeEle.value);
  // Keep both charts aligned with viewport and sidebar changes.
  window.addEventListener("resize", resize);
  getPods();
  sseConnect();
  refreshTotals();
});

onUnmounted(() => {
  dashboardStream.Stop();
  podsStream.Stop();
  if (resizeObserver) resizeObserver.disconnect();
  window.removeEventListener("resize", resize);
});

function updateLatencyChart() {
  const latency = latencySnapshot.value;
  if (!latency) return;
  const hasLatencySamples = [latency.p50, latency.p95, latency.p99].some(value => value != null && Number.isFinite(Number(value)));
  latencyOption.value = {
    title: hasLatencySamples
      ? { show: false }
      : { text: uiT("labels.noLatencySamples"), left: "center", top: "middle", textStyle: { fontSize: 12, color: "#94a3b8", fontWeight: "normal" } },
    tooltip: { trigger: "axis" },
    legend: { data: ["P50", "P95", "P99"], top: 0 },
    grid: { top: 36, left: 64, right: 16, bottom: 28, containLabel: true },
    xAxis: { type: "category", name: "", nameLocation: "middle", nameGap: 24, data: [uiT("labels.last15Minutes")], axisLine: { show: true, lineStyle: { color: "#cbd5e1" } }, axisTick: { show: true }, axisLabel: { color: "#94a3b8" } },
    yAxis: { type: "value", name: uiT("labels.latencySeconds"), nameLocation: "middle", nameGap: 30, nameTextStyle: { color: "#334155", fontSize: 13, fontWeight: 500 }, min: 0, axisLine: { show: true, lineStyle: { color: "#cbd5e1" } }, axisTick: { show: true }, axisLabel: { color: "#475569", fontSize: 12, margin: 10, formatter: (v) => v + " s" }, splitLine: { show: true, lineStyle: { color: "#f1f5f9" } } },
    series: [
      { name: "P50", type: "bar", data: [latency.p50 == null ? null : latency.p50] },
      { name: "P95", type: "bar", data: [latency.p95 == null ? null : latency.p95] },
      { name: "P99", type: "bar", data: [latency.p99 == null ? null : latency.p99] },
    ],
  };
}

function durationLabel(value) {
  const keys = {"5m": "ui.fiveMinutes", "10m": "ui.tenMinutes", "30m": "ui.thirtyMinutes", "6h": "ui.sixHours", "12h": "ui.twelveHours", "24h": "ui.twentyFourHours"};
  return keys[value] ? uiT(keys[value]) : value;
}
watch(() => uiLocale(), () => {
  queuedMessagesOption.value = buildProduceConsumeTrendOption(queues.value, execTime.value);
  updateLatencyChart();
});
</script>

<style scoped>
.home {
  min-width: 0;
  transition: opacity 0.5s ease;
  opacity: 1;
}

.chart-h {
  position: relative;
  height: 300px;
  background: #fff;
  border-radius: 0.75rem;
}

.chart-h-sm {
  position: relative;
  height: 220px;
}

.chart {
  position: absolute;
  inset: 0;
  min-width: 0;
  background-color: #ffffff;
  box-sizing: border-box;
  height: 100%;
  width: 100%;
}

.status-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-weight: 500;
}

.status-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
  display: inline-block;
}

.queue-card {
  border: 1px solid rgba(0, 0, 0, 0.04);
  box-shadow:
    0 -1px 4px rgba(0, 0, 0, 0.025),
    0 2px 4px rgba(0, 0, 0, 0.03),
    0 0 2px rgba(0, 0, 0, 0.018);
}

.kpi-card {
  border-radius: 0.75rem;
  background: #fff;
}

.kpi-label {
  margin-bottom: 0.25rem;
}

.kpi-value {
  font-size: 1.5rem;
  font-weight: 700;
  line-height: 1.2;
}

.kpi-link {
  color: inherit;
}

.kpi-link:hover {
  text-decoration: underline !important;
}

.kpi-primary {
  border-left: 4px solid #0d6efd !important;
}
.kpi-success {
  border-left: 4px solid #198754 !important;
}
.kpi-danger {
  border-left: 4px solid #dc3545 !important;
}
.kpi-info {
  border-left: 4px solid #0dcaf0 !important;
}
.kpi-warning {
  border-left: 4px solid #ffc107 !important;
}
.kpi-secondary {
  border-left: 4px solid #6c757d !important;
}

.type-badge {
  font-weight: 600;
  font-size: 0.7rem;
}
.type-normal {
  background: rgba(13, 110, 253, 0.15);
  color: #0d6efd;
}
.type-delay {
  background: rgba(255, 193, 7, 0.2);
  color: #997404;
}
.type-sequence {
  background: rgba(111, 66, 193, 0.15);
  color: #6f42c1;
}

.metric-card {
  border-style: dashed !important;
  opacity: 0.95;
}

.card-header .btn-link:hover {
  color: #0d6efd !important;
}

/* Shared dashboard table treatment, matching the queue list. */
.table-responsive {
  border: 1px solid #edf0f3;
  border-radius: 0.625rem;
}

.table {
  --bs-table-border-color: #edf0f3;
  --bs-table-hover-bg: rgba(13, 110, 253, 0.035);
  font-size: 0.875rem;
}

.table thead {
  --bs-table-bg: #f8f9fb;
  --bs-table-color: #64748b;
}

.table thead th {
  padding: 0.625rem 1rem;
  font-size: 0.75rem;
  font-weight: 600;
  white-space: nowrap;
}

.table tbody th,
.table tbody td {
  padding: 0.875rem 1rem;
  font-variant-numeric: tabular-nums;
}

.table tbody tr:last-child > * {
  border-bottom-width: 0;
}

.table strong {
  font-weight: 600;
}

.table .small {
  font-size: inherit;
}

.table .badge.text-bg-success {
  background-color: rgba(25, 135, 84, 0.08) !important;
  color: #198754 !important;
}

.table .badge.text-bg-danger {
  background-color: rgba(220, 53, 69, 0.08) !important;
  color: #dc3545 !important;
}

.table .badge.text-bg-warning {
  background-color: rgba(255, 193, 7, 0.15) !important;
  color: #997404 !important;
}

@media (max-width: 575.98px) {
  .table thead th {
    padding: 0.625rem 0.75rem;
  }

  .table tbody th,
  .table tbody td {
    padding: 0.75rem;
  }
}
</style>
