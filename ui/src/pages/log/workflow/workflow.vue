<template>
  <div class="workflow">
    <div class="container-fluid event-content">
      <header class="event-page-header">
        <div>
          <h5>{{ $t('ui.workflowLogs') }}</h5>
          <p>{{ $t('ui.inspectWorkflowActivityReviewExecutionDetailsAndTraceErrors') }}</p>
        </div>
        <span class="page-context">{{ $t('ui.workflowExecution') }}</span>
      </header>

      <Search :form="form" @search="search"/>
      <Spinner v-if="loading" class="log-loading-state"/>
      <div v-else>
        <NoMessage v-if="workflowlogs.length <= 0" class="log-empty-state"/>
        <div v-else>
          <section class="event-results" :aria-label="$t('ui.workflowRecordsSummary')">
          <div class="log-toolbar">
            <div class="results-heading">
              <h6>{{ $t('ui.workflowRecordsSummary') }}</h6>
              <span>{{ $t('ui.valueOnThisPage', { value0: workflowlogs.length }) }}</span>
            </div>
            <Pagination :page="page" :total="total" :cursor="cursor" @changePage="changePage"/>
            <select class="form-select form-select-sm page-size-select" :aria-label="$t('ui.recordsPerPage')"  @change="changeItem">
              <option :selected="pageSize===10" value="10">{{ $t('ui.10Page') }}</option>
              <option value="20"  :selected="pageSize === 20" >{{ $t('ui.20Page') }}</option>
              <option value="50" :selected="pageSize===50">{{ $t('ui.50Page') }}</option>
              <option value="100" :selected="pageSize===100">{{ $t('ui.100Page') }}</option>
            </select>
          </div>
          <div class="row">
            <div class="col-12">

              <div class="table-responsive">
                <table class="table table-hover align-middle mb-0">
                  <thead>
                  <tr>
                    <th scope="col">#</th>
                    <th scope="col">{{ $t('ui.gid') }}</th>
                    <th scope="col">{{ $t('ui.taskId') }}</th>
                    <th scope="col">{{ $t('channel') }}</th>
                    <th scope="col">{{ $t('ui.topic') }}</th>
                    <th scope="col">{{ $t('ui.status') }}</th>
                    <th scope="col">{{ $t('ui.option') }}</th>
                    <th scope="col">{{ $t('ui.statement') }}</th>
                    <th scope="col">{{ $t('ui.error') }}</th>
                    <th scope="col">{{ $t('ui.createdAt') }}</th>
                    <th scope="col">{{ $t('ui.updatedAt') }}</th>
                    <th scope="col">{{ $t('ui.action') }}</th>
                  </tr>
                  </thead>
                  <tbody>
                  <tr v-for="(item, key) in workflowlogs" :key="key">
                    <td>{{item.auto_id}}</td>
                    <td><router-link to="" class="workflow-link">{{item.Gid}}</router-link></td>
                    <td class="message-id-cell">{{item.TaskId}}</td>
                    <td>{{item.Channel}}</td>
                    <td>{{item.Topic}}</td>
                    <td>
                      <span class="status-badge workflow-status">{{ $uiText(item.Status) }}</span>
                    </td>
                    <td>
                      {{ $uiText(item.Option) }}
                    </td>
                    <td><div class="workflow-long-text">{{item.Statement}}</div></td>
                    <td><div class="workflow-long-text">{{item.Error}}</div></td>
                    <td class="timestamp-cell">{{item.CreatedAt}}</td>
                    <td class="timestamp-cell">{{item.UpdatedAT}}</td>
                    <td class="text-center text-nowrap action-cell">
                      <DeleteIcon @action="deleteModal(item)" style="margin:0 .25rem;"/>
                    </td>
                  </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>
          <div class="log-toolbar log-toolbar-footer">
            <Pagination :page="page" :total="total" :cursor="cursor" @changePage="changePage"/>
            <select class="form-select form-select-sm page-size-select" :aria-label="$t('ui.recordsPerPage')"  @change="changeItem">
              <option :selected="pageSize===10" value="10">{{ $t('ui.10Page') }}</option>
              <option value="20"  :selected="pageSize === 20" >{{ $t('ui.20Page') }}</option>
              <option value="50" :selected="pageSize===50">{{ $t('ui.50Page') }}</option>
              <option value="100" :selected="pageSize===100">{{ $t('ui.100Page') }}</option>
            </select>
          </div>
          </section>
        </div>
      </div>
    </div>
    <Action :label="deleteLabel" :id="showDeleteModal" :data-id="deleteId" @action="deleteInfo">
      <template #title>{{ $t('sureDelete') }}</template>
    </Action>
    <Btoast :id="id" ref="toastRef">
    </Btoast>
    <LoginModal :id="noticeId" ref="loginModal"/>
  </div>
</template>
<script setup>
import { ref,onMounted,onUnmounted,computed } from "vue";
import Pagination from "../../components/pagination.vue";
import DeleteIcon from "../../components/icons/delete_icon.vue";
import Action from "../../components/action.vue";
import Btoast from "../../components/btoast.vue";
import LoginModal from "../../components/loginModal.vue";
import Spinner from "../../components/spinner.vue";
import NoMessage from "../../components/noMessage.vue";
import Search from "./search.vue";

const [id,toastRef] = [ref("userToast"),ref(null)];
const [workflowlogs,page,pageSize,total,cursor] = [ref([]),ref(1),ref(10),ref(0),ref(0)];
const [deleteLabel,showDeleteModal,deleteId] = [ref("deleteLabel"),ref("showDeleteModal"),ref("")];
const [noticeId,loginModal] = [ref("staticBackdrop"),ref("loginModal")];
const loading = ref(false);
// logs
const getWorkFLowLogs=(async (pageV,pageSizeV,channelName,topicName,status)=>{
  loading.value = true;
  try {
    let res = await workflowApi.List(pageV,pageSizeV,channelName,topicName,status);

    let ndata = res.data || [];

    ndata = ndata.map((item,index)=>{
      return {
        ...item,
        auto_id:(pageV -1 ) * pageSizeV + index + 1
      }
    })

    workflowlogs.value = ndata;
    total.value = res.total;
    page.value =  res.cursor;
    cursor.value = res.cursor;
    setTimeout(()=>{
      loading.value = false;
    },800)
  }catch (err) {
    //401 error
    if (err?.response?.status === 401){
      loginModal.value.error(err);
      return;
    }
    toastRef.value.show(err);
  }

})

const form = ref({
  channelName:"",
  topicName:"",
  status:""
})
const search = async ()=>{
  return await getWorkFLowLogs(page.value,pageSize.value,form.value.channelName,form.value.topicName,form.value.status);
}

function changeItem(e){
  pageSize.value = parseInt(e.target.value);
  Storage.SetItem("pageSize",pageSize.value);
  getWorkFLowLogs(page.value,pageSize.value,form.value.channelName,form.value.topicName,form.value.status);
}

// paging
function changePage(pageVal,cursorVal){
  page.value = pageVal;
  cursor.value = cursorVal;
  Storage.SetItem("page",pageVal);
  getWorkFLowLogs(page.value,pageSize.value,form.value.channelName,form.value.topicName,form.value.status);
}

function deleteModal(item){
  deleteId.value = "";
  const ele = document.getElementById("showDeleteModal");
  deleteModal.value = new bootstrap.Modal(ele);
  deleteModal.value.show(ele);
  deleteId.value = item._id;
}

async function deleteInfo(){
  deleteModal.value.hide();
  if(deleteId.value === ""){
    toastRef.value.show("errors.missingId");
    return;
  }
  try {
    let res = await workflowApi.Delete(deleteId.value);

    deleteModal.value.hide();
    toastRef.value.show("success");
    await getWorkFLowLogs(page.value,pageSize.value,form.value.channelName,form.value.topicName,form.value.status);

  }catch (err) {
    //401 error
    if (err?.response?.status === 401){
      loginModal.value.error(err);
      return;
    }
    toastRef.value.show(err);
  }

}

onMounted(()=>{
  page.value = Storage.GetItem("page")??1;
  pageSize.value = parseInt(Storage.GetItem("pageSize"))??10;

  getWorkFLowLogs(page.value,pageSize.value,form.value.channelName,form.value.topicName,form.value.status);

})

onUnmounted(()=>{
  Storage.SetItem("page",1);
  Storage.SetItem("pageSize",10);
})

</script>
<style scoped>
.workflow {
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

.message-id-cell {
  color: #64748b;
  font-family: var(--bs-font-monospace);
  font-size: 0.8125rem;
}

.topic-filter {
  color: #0d6efd;
  font-weight: 500;
}

.topic-filter:hover {
  color: #0a58ca;
  text-decoration: underline;
}

.type-badge,
.status-badge {
  display: inline-flex;
  align-items: center;
  padding: 0.25rem 0.5rem;
  border-radius: 5px;
  font-size: 0.75rem;
  font-weight: 500;
  white-space: nowrap;
}

.type-badge {
  background: #f1f5f9;
  color: #475569;
}

.status-success {
  background: rgba(25, 135, 84, 0.08);
  color: #198754;
}

.status-failed {
  background: rgba(220, 53, 69, 0.08);
  color: #dc3545;
}

.status-published {
  background: rgba(255, 193, 7, 0.15);
  color: #997404;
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
  .workflow {
    transition: none;
  }
}

.table tbody th {
  padding: 0.875rem 1rem;
  vertical-align: middle;
  font-weight: 400;
  font-variant-numeric: tabular-nums;
}

.workflow-link {
  color: #0d6efd;
  text-decoration: none;
}

.workflow-link:hover {
  color: #0a58ca;
  text-decoration: underline;
}

.workflow-status {
  background: #f1f5f9;
  color: #475569;
}

.workflow-long-text {
  min-width: 12rem;
  max-width: 24rem;
  white-space: normal;
  overflow-wrap: anywhere;
}

.timestamp-cell {
  color: #64748b;
  white-space: nowrap;
  font-size: 0.8125rem;
}
</style>
