<template>
  <div class="opt-log">
    <header class="event-page-header">
      <div>
        <h5>{{ $t('ui.operationLogs') }}</h5>
        <p>{{ $t('ui.reviewAccountActivityVisitedEndpointsAndOperationDetails') }}</p>
      </div>
      <span class="page-context">{{ $t('ui.administrationAudit') }}</span>
    </header>

    <Spinner v-if="loading" class="log-loading-state"/>
    <div v-else>
      <NoMessage v-if="list.length <= 0" class="log-empty-state"/>
      <div v-else>
        <section class="event-results" :aria-label="$t('ui.operationRecords')">
        <div class="log-toolbar">
          <div class="results-heading">
            <h6>{{ $t('ui.operationRecords') }}</h6>
            <span>{{ $t('ui.valueOnThisPage', { value0: list.length }) }}</span>
          </div>
          <Pagination :page="page" :total="total" :cursor="cursor" @changePage="changePage"/>
        </div>
        <div class="table-responsive">
        <table class="table table-hover align-middle mb-0">
          <thead>
          <tr>
            <th scope="col" class="w-table-number">#</th>
            <th scope="col" class="text-nowrap">{{ $t('ui.id') }}</th>
            <th scope="col" class="text-nowrap">{{ $t('ui.addTime') }}</th>
            <th scope="col" class="text-nowrap">{{ $t('ui.account') }}</th>
            <th scope="col" class="text-nowrap">{{ $t('ui.visit') }}</th>
            <th scope="col" class="text-nowrap">{{ $t('ui.data') }}</th>
            <th scope="col" class="text-center">{{ $t('ui.action') }}</th>
          </tr>
          </thead>
          <tbody>
          <tr v-for="(item, key) in list" :key="key">
            <td class="row-number">{{parseInt(key)+1}}</td>
            <td class="record-id">{{item._id}}</td>
            <td>
              <pre><code>{{item.addTime}}</code></pre>
            </td>
            <td class="account-cell">{{item.user}}</td>
            <td>
          <span class="d-inline-block text-truncate visit-value">
            <pre><code>{{item.uri}}</code></pre>
          </span>
            </td>
            <td>
          <span class="d-inline-block text-truncate data-value">
            {{item.data}}
          </span>
            </td>
            <td class="text-center text-nowrap action-cell">
              <Delete_icon @action="deleteShowModal(item)"/>
            </td>
          </tr>
          </tbody>
        </table>
        </div>
        <div class="log-toolbar log-toolbar-footer">
          <Pagination :page="page" :total="total" :cursor="cursor" @changePage="changePage"/>
        </div>
        </section>
      </div>
    </div>

    <Btoast :id="id" ref="toastRef"/>
    <Action :label="deleteLabel" :id="showDeleteModal" :data-id="mid" @action="deleteLog">
      <template #title="{title}">
        {{ $t('ui.areYouSureToDelete') }}
      </template>
    </Action>
    <LoginModal :id="loginId" ref="loginModal"/>
  </div>
</template>
<script setup>
import { ref,onMounted,onUnmounted } from "vue";
import Delete_icon from "../components/icons/delete_icon.vue";
import Btoast from "../components/btoast.vue";
import Action from "../components/action.vue";
import Pagination from "../components/pagination.vue";
import LoginModal from "../components/loginModal.vue";
import Spinner from "../components/spinner.vue";
import NoMessage from "../components/noMessage.vue";

const [list,id,toastRef] = [ref([]),ref("optLog"),ref(null)];
const [deleteLabel,showDeleteModal,deleteModal,mid] = [ref("deleteLabel"),ref("showDeleteModal"),ref(null),ref("")];
const [page,pageSize,total,cursor] = [ref(1),ref(10),ref(0),ref(1)];

const [loginId,loginModal] = [ref("staticBackdrop"),ref("loginModal")];
const loading = ref(false);

const getOptLogs = (async (pageV,pageSizev)=>{
  loading.value = true;
  try {
    let res = await logApi.OptLog(pageV,pageSizev);
    list.value = res.data ?? [];
    total.value = Math.ceil(res.total / pageSize.value);
    cursor.value = res.cursor;
    setTimeout(()=>{
      loading.value = false;
    },800);
  }catch (e) {
    if(e.status === 401){
      loginModal.value.error(new Error(e));
      return
    }
    toastRef.value.show(e);
  }

})
onMounted( ()=>{
  getOptLogs(page.value,pageSize.value);
})

onUnmounted(()=>{
})

function deleteShowModal(item){
  mid.value = "";
  const ele = document.getElementById("showDeleteModal");
  deleteModal.value = new bootstrap.Modal(ele);
  deleteModal.value.show(ele);
  mid.value = item._id;
}

async function deleteLog(){

  try {
    let res = await logApi.DeleteOptLog(mid.value);
    deleteModal.value.hide();
    toastRef.value.show("success");
    await getOptLogs(page.value,pageSize.value);
  }catch (e) {
    if(e.status === 401){
      loginModal.value.error(new Error(e));
      return
    }
    toastRef.value.show(e);
  }
}

async function changePage(pageo,cursoro){

  page.value = pageo;
  let res = await logApi.OptLog(page.value,pageSize.value);
  list.value = res.data;
  total.value = Math.ceil(res.total / pageSize.value);
  cursor.value = cursoro;
}

</script>

<style scoped>
.opt-log {
  transition: opacity 0.5s ease;
  opacity: 1;
}

.event-content {
  padding: 0;
}

.event-page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1.5rem;
}

.event-page-header h5 {
  margin: 0 0 0.375rem;
  font-size: 1.25rem;
  font-weight: 600;
}

.event-page-header p {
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

.event-results {
  margin-top: 1.5rem;
  border: 1px solid #e2e8f0;
  border-radius: 0.75rem;
  background: #fff;
  box-shadow:
    0 -1px 4px rgba(0, 0, 0, 0.025),
    0 2px 4px rgba(0, 0, 0, 0.03),
    0 0 2px rgba(0, 0, 0, 0.018);
}

.log-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 0.75rem;
  padding: 1rem 1.25rem;
}

.results-heading {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.625rem;
  margin-right: auto;
}

.results-heading h6 {
  margin: 0;
  font-size: 1rem;
  font-weight: 600;
}

.results-heading > span {
  color: #6c757d;
  font-size: 0.75rem;
}

.log-toolbar-footer {
  border-top: 1px solid #edf0f3;
}

.page-size-select {
  flex: 0 0 auto;
  width: 112px;
  min-height: 34px;
  border-color: #e2e8f0;
  border-radius: 6px;
  color: #475569;
  font-size: 0.8125rem;
  cursor: pointer;
}

.log-toolbar :deep(.pagination) {
  flex-wrap: wrap;
  margin-bottom: 0;
}

.log-toolbar :deep(.page-link) {
  --bs-pagination-padding-x: 0.625rem;
  --bs-pagination-padding-y: 0.375rem;
  --bs-pagination-font-size: 0.8125rem;
  --bs-pagination-color: #64748b;
  --bs-pagination-border-color: #e2e8f0;
  --bs-pagination-hover-color: #0d6efd;
  --bs-pagination-hover-bg: #f8f9fb;
  --bs-pagination-hover-border-color: #e2e8f0;
  --bs-pagination-active-bg: #eff6ff;
  --bs-pagination-active-color: #0d6efd;
  --bs-pagination-active-border-color: #bfdbfe;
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

.table tbody td {
  padding: 0.875rem 1rem;
  vertical-align: middle;
  font-variant-numeric: tabular-nums;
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

.action-cell :deep(.btn) {
  --bs-btn-color: #64748b;
  --bs-btn-bg: transparent;
  --bs-btn-border-color: #e2e8f0;
  --bs-btn-hover-color: #0d6efd;
  --bs-btn-hover-bg: #eff6ff;
  --bs-btn-hover-border-color: #bfdbfe;
  --bs-btn-active-color: #0d6efd;
  --bs-btn-active-bg: #dbeafe;
  --bs-btn-active-border-color: #bfdbfe;
  border-radius: 6px;
}

.action-cell :deep(.btn-danger) {
  --bs-btn-color: #b4545e;
  --bs-btn-hover-color: #dc3545;
  --bs-btn-hover-bg: #fff1f2;
  --bs-btn-hover-border-color: #fecdd3;
  --bs-btn-active-color: #dc3545;
  --bs-btn-active-bg: #ffe4e6;
  --bs-btn-active-border-color: #fecdd3;
}

.action-cell :deep(.btn:focus-visible) {
  outline: 2px solid #0d6efd;
  outline-offset: 2px;
}

@media (max-width: 767.98px) {
  .event-page-header {
    align-items: flex-start;
    flex-direction: column;
  }

  .log-toolbar {
    padding: 0.875rem;
  }

  .results-heading {
    flex-basis: 100%;
  }
}

@media (prefers-reduced-motion: reduce) {
  .opt-log {
    transition: none;
  }
}
.table tbody .empty-state-cell {
  padding: 0;
  --bs-table-hover-bg: transparent;
}

.row-number,
.record-id {
  color: #64748b;
}

.record-id {
  font-family: var(--bs-font-monospace);
  font-size: 0.8125rem;
  white-space: nowrap;
}

.account-cell {
  font-weight: 500;
}

.table pre {
  margin: 0;
  color: #475569;
  font-size: 0.8125rem;
  line-height: 1.6;
}

.table .visit-value,
.table .data-value {
  display: block !important;
  max-width: 24rem;
  vertical-align: middle;
}

.table .visit-value pre {
  overflow: hidden;
  text-overflow: ellipsis;
}

@media (max-width: 767.98px) {
  .table .visit-value,
  .table .data-value {
    max-width: 16rem;
  }
}
</style>