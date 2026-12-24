<template>
  <div class="container-fluid event-content">
    <header class="event-page-header">
        <div>
          <h5>{{ $t('ui.deadLetterLogs') }}</h5>
          <p>{{ $t('ui.inspectDeadLettersReviewPayloadsAndManageFailedMessages') }}</p>
        </div>
        <span class="page-context">{{ $t('ui.messageDeadLetter') }}</span>
      </header>
    <div class="dlq">
      <Search :form="form" @search="search"/>

      <Spinner v-if="loading" class="log-loading-state"/>
      <div v-else>
        <NoMessage v-if="logs.length <= 0" class="log-empty-state"/>
        <div v-else>
          <section class="event-results" :aria-label="$t('ui.deadLettersRecords')">
          <div class="log-toolbar">
            <div class="results-heading">
              <h6>{{ $t('ui.deadLetters') }}</h6>
              <span>{{ $t('ui.valueOnThisPage', { value0: logs.length }) }}</span>
            </div>
            <Pagination :page="page" :total="total" :cursor="cursor" @changePage="changePage"/>
            <select class="form-select form-select-sm page-size-select" :aria-label="$t('ui.recordsPerPage')"  @change="changeItem">
              <option :selected="pageSize===10" value="10">{{ $t('ui.10Page') }}</option>
              <option value="20"  :selected="pageSize === 20" >{{ $t('ui.20Page') }}</option>
              <option value="50" :selected="pageSize===50">{{ $t('ui.50Page') }}</option>
              <option value="100" :selected="pageSize===100">{{ $t('ui.100Page') }}</option>
            </select>
          </div>

          <div class="table-responsive">
          <table class="table table-hover align-middle mb-0">
            <thead>
            <tr>
              <th scope="col">#</th>
              <th scope="col">{{ $t('ui.messageID') }}</th>
              <th scope="col">{{ $t('channel') }}</th>
              <th scope="col">{{ $t('ui.topic') }}</th>
              <th scope="col">{{ $t('ui.moodType') }}</th>
              <th scope="col">{{ $t('ui.addTime') }}</th>
              <th scope="col">{{ $t('ui.payload') }}</th>
              <th scope="col">{{ $t('ui.action') }}</th>
            </tr>
            </thead>
            <tbody>
            <tr v-for="(item, key) in logs" :key="key">
              <th scope="row">
                {{item.auto_id}}
              </th>
              <th scope="row" class="message-id-cell">
                <Copy :text="item.id" />
              </th>
              <td>{{item.channel}}</td>
              <td><div @click="filter(item.topic)" class="topic-filter" style="cursor: copy">{{item.topic}}</div></td>
              <td><span class="type-badge">{{ $uiText(item.moodType) }}</span></td>
              <td>
                <TimeToolTips :past-time="item.addTime"/>
              </td>
              <td>
                <More :payload="item.payload"/>
              </td>
              <td class="text-center text-nowrap action-cell">
                <RetryIcon @action="retryModal(item)" style="margin: 0 .25rem"/>
                <DeleteIcon @action="deleteModal(item)" style="margin:0 .25rem;"/>
                <DetailIcon @action="detail(item)" style="margin:0 .25rem"/>
              </td>
            </tr>
            </tbody>

          </table>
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
    <Action :label="retryLabel" :id="showRetryModal" :data-id="dataId" :warning="$t('retryWarningHtml')" :info="$t('retryInfoHtml')" @action="retryInfo">
      <template #title="{title}">
        {{$t("sureRetry")}}
      </template>
    </Action>
    <Action :label="deleteLabel" :id="showDeleteModal" :data-id="dataId" :warning="$t('deleteRoleWarningHtml')" :info="$t('deleteRoleInfoHtml')" @action="deleteInfo">
      <template #title="{title}">
        {{$t("sureDelete")}}
      </template>
    </Action>
    <Btoast :id="id" ref="toastRef" />

    <LoginModal :id="noticeId" ref="loginModal"/>
  </div>
</template>
<script setup>
import { ref,onMounted } from "vue";
import { useRouter,useRoute } from 'vueRouter';
import Pagination from "../../components/pagination.vue";
import RetryIcon from "../../components/icons/retry_icon.vue";
import DeleteIcon from "../../components/icons/delete_icon.vue";
import DetailIcon from "../../components/icons/detail_icon.vue";
import Action from "../../components/action.vue";
import Btoast from "../../components/btoast.vue";
import LoginModal from "../../components/loginModal.vue";
import TimeToolTips from "../../components/timeToolTips.vue";
import More from "../../components/more.vue";
import Copy from "../../components/copy.vue";
import Search from "./search.vue";
import Spinner from "../../components/spinner.vue";
import NoMessage from "../../components/noMessage.vue";

const [id,toastRef] = [ref("userToast"),ref(null)];
const [page,pageSize,total,cursor,logs] = [ref(1),ref(10),ref(0),ref(0),ref([])];

const [retryLabel,showRetryModal,dataId,retryItem] = [ref("retryLabel"),ref("showRetryModal"),ref(""),ref({})];
const [deleteLabel,showDeleteModal,deleteId] = [ref("deleteLabel"),ref("showDeleteModal"),ref("")];

const [noticeId,loginModal] = [ref("staticBackdrop"),ref("loginModal")];
const loading = ref(false);

const form = ref({
  id:"",
  moodType:"",
  status:"",
  topicName:""
});

const filter = ((topic)=>{
  form.value.topicName = topic;
  search();
})

const search = (()=>{
  sessionStorage.setItem("dlqSearch",JSON.stringify(form.value));
  //page.value = 1;
  dlqLogs();
})

const maskString = ((id)=>{
  return Base.MaskString(id)
})

function changeItem(e){
  let pageSizeFromE = e.target.value;
  Storage.SetItem("pageSize",pageSizeFromE);
  pageSize.value = parseInt(pageSizeFromE);
  dlqLogs();
}

async function dlqLogs() {
  loading.value = true;
  try {
    let res = await dlqApi.List(page.value,pageSize.value,form.value.id,form.value.status,form.value.moodType,form.value.topicName);
    const{cursor:resCursor,data,total:resTotal} = res;
    let ndata = data || [];
    ndata = ndata.map((item,index)=>{
      return {
        ...item,
        auto_id:(page.value -1 ) * pageSize.value + index + 1
      }
    })
    logs.value = ndata ?? [];
    total.value = resTotal;
    page.value =  resCursor;
    cursor.value = resCursor;
    setTimeout(()=>{
      loading.value = false;
    },800);
  }catch (err) {
    //401 error
    if (err?.response?.status === 401){
      loginModal.value.error(err);
      return;
    }
    //normal error
    toastRef.value.show(err);
  }
}

onMounted( ()=>{
  if(sessionStorage.getItem("dlqSearch")){
    form.value = JSON.parse(sessionStorage.getItem("dlqSearch"));
  }
  if(sessionStorage.getItem("DlqPage")){
    page.value = parseInt(sessionStorage.getItem("DlqPage"));
  }

  dlqLogs();
})

const [uRouter] = [useRouter()];
function detail(item){
  uRouter.push("/admin/log/dlq/detail/"+item._id);
}

function retryModal(item){
  retryItem.value = {};
  dataId.value = "";
  const eleRetry = document.getElementById("showRetryModal");
  retryModal.value = new bootstrap.Modal(eleRetry);
  retryModal.value.show(eleRetry);
  retryItem.value = item;
  dataId.value = item._id;
}

async function retryInfo(){
  retryModal.value.hide();
  if(dataId.value === ""){
    toastRef.value.show("errors.missingId");
    return;
  }
  try{
    let res = await dlqApi.Retry(dataId.value,retryItem.value);
    toastRef.value.show("success");
    await dlqLogs();
  }catch (err) {
    if (err?.response?.status === 401){
      loginModal.value.error(err);
      return;
    }
    toastRef.value.show(err);
  }
}

function deleteModal(item){
  deleteId.value = "";
  dataId.value = "";
  const ele = document.getElementById("showDeleteModal");
  deleteModal.value = new bootstrap.Modal(ele);
  deleteModal.value.show(ele);
  deleteId.value = item._id;
  dataId.value = item._id;
}

async function deleteInfo(){
  deleteModal.value.hide();
  if(deleteId.value === ""){
    toastRef.value.show("errors.missingId");
    return;
  }
  try {
    let res = await dlqApi.Delete(deleteId.value);
    toastRef.value.show("success");
    await dlqLogs();
  }catch (err) {
    if (err?.response?.status === 401){
      loginModal.value.error(err);
      return;
    }
    toastRef.value.show(err);
  }
}

function changePage(pageVal,cursorVal){
  page.value = pageVal;
  cursor.value = cursorVal;
  sessionStorage.setItem("DlqPage",page.value);

  dlqLogs();
}

</script>
<style scoped>
.dlq {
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
  .dlq {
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
