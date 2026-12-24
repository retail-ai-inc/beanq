<template>
  <div class="schedule">
    <header class="queue-page-header">
      <div>
        <h5 class="queue-page-title">{{ $t('ui.scheduledQueues') }}</h5>
        <p class="queue-page-description">{{ $t('ui.exploreScheduledQueuesInspectTopicStateAndTrackProcessing') }}</p>
      </div>
      <span class="page-context">{{ $t('ui.channelTopic') }}</span>
    </header>

    <Spinner v-if="loading"/>
    <div v-else>
      <NoMessage v-if="JSON.stringify(schedules) == '{}'"/>
      <div v-else>
        <section class="queue-summary" :aria-label="$t('ui.scheduleSummaryOnThisPage')">
          <div class="summary-heading">
            <span class="summary-title">{{ $t('ui.currentPage') }}</span>
            <span class="summary-caption">{{ $t('ui.loadedScheduledTopics') }}</span>
          </div>
          <dl class="summary-metrics">
            <div class="summary-metric">
              <dt>{{ $t('ui.channels') }}</dt>
              <dd>{{ Object.keys(schedules).length }}</dd>
            </div>
            <div class="summary-metric">
              <dt>{{ $t('ui.topics') }}</dt>
              <dd>{{ Object.values(schedules).reduce((count, items) => count + items.length, 0) }}</dd>
            </div>
            <div class="summary-metric">
              <dt>{{ $t('ui.runningTopics') }}</dt>
              <dd class="text-success">{{ Object.values(schedules).reduce((count, items) => count + items.filter((topic) => topic.state === 'Run').length, 0) }}</dd>
            </div>
          </dl>
        </section>

        <div class="queue-list-heading">
          <h6>{{ $t('ui.channels') }}</h6>
          <span>{{ $t('ui.expandAChannelToInspectItsTopics') }}</span>
        </div>
        <Pagination :page="page" :total="total" @changePage="changePage"/>
        <div class="accordion" id="schedule-ui-accordion">
          <section class="accordion-item" v-for="(item, key) in schedules" :key="key">
            <h2 class="accordion-header">
              <button class="accordion-button" type="button" data-bs-toggle="collapse" :data-bs-target="setScheduleId(key)" aria-expanded="true" :aria-controls="key">
                <span class="channel-icon" aria-hidden="true">
                  <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
                    <circle cx="12" cy="12" r="8"/>
                    <path d="M12 7v5l3 2"/>
                  </svg>
                </span>
                <span class="channel-heading">
                  <span class="channel-label">{{ $t('channel') }}</span>
                  <span class="channel-name">{{ key }}</span>
                </span>
                <span class="channel-count">{{ item.length }} <span>{{ $t('ui.topicCountLabel') }}</span></span>
              </button>
            </h2>
            <div :id="key" class="accordion-collapse collapse show" data-bs-parent="#schedule-ui-accordion">
              <div class="accordion-body">
                <div class="table-responsive">
                  <table class="table table-hover align-middle mb-0">
                    <caption class="visually-hidden">{{ $t('ui.scheduledTopicsInChannelValue', { value0: key }) }}</caption>
                    <thead>
                      <tr>
                        <th scope="col" class="topic-column">{{ $t('ui.topic') }}</th>
                        <th scope="col">{{ $t('ui.state') }}</th>
                        <th scope="col" class="numeric-column">{{ $t('ui.size') }}</th>
                        <th scope="col" class="numeric-column">{{ $t('ui.memoryUsage') }}</th>
                        <th scope="col" class="numeric-column">{{ $t('ui.processed') }}</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(d, k) in item" :key="k">
                        <th scope="row"><span class="topic-name">{{ d.topic }}</span></th>
                        <td>
                          <span class="state-badge" :class="d.state == 'Run' ? 'state-running' : 'state-stopped'">
                            <span class="state-dot" aria-hidden="true"></span>{{ $uiText(d.state) }}
                          </span>
                        </td>
                        <td class="numeric-column">{{ d.size }}</td>
                        <td class="numeric-column">{{ d.memory }}</td>
                        <td class="numeric-column">{{ d.process }}</td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </div>
            </div>
          </section>
        </div>
        <Pagination :page="page" :total="total" @changePage="changePage"/>
      </div>
    </div>

    <LoginModal :id="loginId" ref="loginModal"/>
    <Btoast :id="id" ref="toastRef"></Btoast>
  </div>
</template>

<script setup>

import { ref,onMounted } from "vue";
import Pagination from "./components/pagination.vue";
import DeleteIcon from "./components/icons/delete_icon.vue";
import Btoast from "./components/btoast.vue";
import Log from "./log.vue";
import LoginModal from "./components/loginModal.vue";
import Spinner from "./components/spinner.vue";
import NoMessage from "./components/noMessage.vue";

const [
  page,
  total,
  schedules,
  id,
  toastRef
] = [ref(1),ref(1),ref([]),ref("liveToast"),ref(null)];
const [loginId,loginModal] = [ref("staticBackdrop"),ref("loginModal")];
const loading = ref(false);

function deleteModal(item){}

const changePage = ((page,cursor)=>{
  getSchedule(page);
})

const getSchedule = (async (pageCurr)=>{
  loading.value = true;
  try{
    let data = await scheduleApi.GetSchedule(pageCurr,10);
    schedules.value = data;
    total.value = Math.ceil(data.length / 10);
    setTimeout(()=>{
      loading.value = false;
    },800)
  }catch (e) {
    if(e.status === 401){
      loginModal.value.error(new Error(e));
      return
    }
    toastRef.value.show(e);
  }
})

onMounted(()=>{
  getSchedule(page.value);
})

function setScheduleId(id){
  return "#"+id;
}

</script>

<style scoped>
.schedule {
  color: var(--bs-body-color);
  transition: opacity 0.5s ease;
  opacity: 1;
}

.queue-page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1.5rem;
}

.queue-page-title {
  margin: 0 0 0.375rem;
  font-size: 1.25rem;
  font-weight: 600;
}

.queue-page-description {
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

.queue-summary {
  display: flex;
  align-items: center;
  gap: 2rem;
  margin-bottom: 1.75rem;
  padding: 1.25rem 1.5rem;
  border: 1px solid #e9ecef;
  border-radius: 0.75rem;
  background: #f8f9fb;
}

.summary-heading {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.summary-title {
  font-size: 0.875rem;
  font-weight: 600;
}

.summary-caption,
.summary-metric dt {
  color: #6c757d;
  font-size: 0.75rem;
  font-weight: 400;
}

.summary-metrics {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  flex: 1;
  gap: 1.5rem;
  margin: 0;
}

.summary-metric {
  padding-left: 1.5rem;
  border-left: 1px solid #e2e8f0;
}

.summary-metric dd {
  margin: 0.125rem 0 0;
  font-size: 1.5rem;
  font-weight: 600;
  line-height: 1.25;
  font-variant-numeric: tabular-nums;
}

.queue-list-heading {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 0.75rem;
  margin-bottom: 0.75rem;
}

.queue-list-heading h6 {
  margin: 0;
  font-size: 1rem;
  font-weight: 600;
}

.queue-list-heading > span {
  color: #6c757d;
  font-size: 0.75rem;
}

.accordion {
  --bs-accordion-color: var(--bs-body-color);
  --bs-accordion-bg: #fff;
  --bs-accordion-border-radius: 0.75rem;
  --bs-accordion-inner-border-radius: calc(0.75rem - 1px);
  --bs-accordion-btn-color: var(--bs-body-color);
  --bs-accordion-active-color: var(--bs-body-color);
  --bs-accordion-active-bg: #fff;
  --bs-accordion-btn-focus-box-shadow: none;
}

.accordion .accordion-item {
  margin-bottom: 1.25rem;
  border: 1px solid #e2e8f0;
  border-radius: 0.75rem;
  box-shadow:
    0 -1px 4px rgba(0, 0, 0, 0.025),
    0 2px 4px rgba(0, 0, 0, 0.03),
    0 0 2px rgba(0, 0, 0, 0.018);
}

.accordion-button {
  gap: 0.75rem;
  padding: 1rem 1.25rem;
  border-radius: calc(0.75rem - 1px);
  font-size: 1rem;
  line-height: 1.5;
}

.accordion-button:not(.collapsed) {
  border-radius: calc(0.75rem - 1px) calc(0.75rem - 1px) 0 0;
  box-shadow: none;
}

.accordion-button::after {
  flex-shrink: 0;
  width: 1rem;
  height: 1rem;
  margin-left: 0.25rem;
  background-image: var(--bs-accordion-btn-icon);
  background-size: 1rem;
  opacity: 0.65;
}

.accordion-button:hover {
  background-color: #f8f9fa;
}

.accordion-button:focus-visible {
  outline: 2px solid #0d6efd;
  outline-offset: -3px;
}

.channel-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 38px;
  width: 38px;
  height: 38px;
  border: 1px solid rgba(13, 110, 253, 0.08);
  border-radius: 9px;
  background: rgba(13, 110, 253, 0.06);
  color: #0d6efd;
}

.channel-heading {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
}

.channel-label {
  color: #6c757d;
  font-size: 0.7rem;
  font-weight: 400;
}

.channel-name {
  font-size: 1rem;
  font-weight: 600;
  overflow-wrap: anywhere;
}

.channel-count {
  flex-shrink: 0;
  padding: 0.25rem 0.625rem;
  border-radius: 6px;
  background: #f1f5f9;
  color: #475569;
  font-size: 0.75rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.channel-count > span {
  margin-left: 0.125rem;
  font-weight: 400;
}

.accordion-body {
  padding: 0;
}

.table-responsive {
  border-radius: 0 0 calc(0.75rem - 1px) calc(0.75rem - 1px);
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
  border-top: 1px solid #edf0f3;
  font-size: 0.75rem;
  font-weight: 600;
  white-space: nowrap;
}

.table tbody th,
.table tbody td {
  padding: 0.875rem 1rem;
}

.table tr > :first-child {
  padding-left: 1.25rem;
}

.table tr > :last-child {
  padding-right: 1.25rem;
}

.table tbody tr:last-child > * {
  border-bottom-width: 0;
}

.topic-column {
  width: 35%;
}

.topic-name {
  color: var(--bs-body-color);
  font-weight: 600;
  overflow-wrap: anywhere;
}

.numeric-column {
  text-align: right;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.state-badge {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
  padding: 0.25rem 0.5rem;
  border-radius: 5px;
  font-size: 0.75rem;
  font-weight: 500;
  white-space: nowrap;
}

.state-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

.state-running {
  background: rgba(25, 135, 84, 0.08);
  color: #198754;
}

.state-stopped {
  background: rgba(220, 53, 69, 0.08);
  color: #dc3545;
}

@media (max-width: 767.98px) {
  .queue-page-header,
  .queue-summary,
  .queue-list-heading {
    align-items: flex-start;
    flex-direction: column;
  }

  .queue-summary {
    gap: 1rem;
    padding: 1rem;
  }

  .summary-metrics {
    width: 100%;
    gap: 0.75rem;
  }

  .summary-metric {
    padding-left: 0.75rem;
  }

  .summary-metric:first-child {
    padding-left: 0;
    border-left: 0;
  }

  .summary-metric dd {
    font-size: 1.25rem;
  }

  .accordion-button {
    gap: 0.5rem;
    padding: 0.875rem;
  }

  .channel-count > span {
    display: none;
  }
}

@media (prefers-reduced-motion: reduce) {
  .schedule {
    transition: none;
  }
}
</style>
