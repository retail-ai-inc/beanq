<template>
  <div class="event">

    <div class="container-fluid event-content">
      <header class="event-page-header">
        <div>
          <h5>{{ $t('ui.eventLogs') }}</h5>
          <p>{{ $t('ui.inspectMessageActivityFilterEventsAndManageIndividualRecords') }}</p>
        </div>
        <span class="page-context">{{ $t('ui.messageEvent') }}</span>
      </header>
      <!--search-->
      <Search :form="form" @search="search"/>
      <Spinner v-if="loading" class="log-loading-state"/>
      <!--search end-->
      <section class="event-results" :aria-label="$t('ui.eventRecords')">
      <div class="log-toolbar">
        <div class="results-heading">
          <h6>{{ $t('ui.eventRecords') }}</h6>
          <span>{{ $t('ui.valueOnThisPage', { value0: eventLogs.length }) }}</span>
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
                  <th scope="col" class="text-nowrap">#</th>
                  <th scope="col" class="text-nowrap">{{ $t('ui.messageID') }}</th>
                  <th scope="col" class="text-nowrap">{{ $t('channel') }}</th>
                  <th scope="col" class="text-nowrap">{{ $t('ui.topic') }}</th>
                  <th scope="col" class="text-nowrap">{{ $t('ui.moodType') }}</th>
                  <th scope="col" class="text-center">{{ $t('ui.status') }}</th>
                  <th scope="col" class="text-nowrap">{{ $t('ui.addTime') }}</th>
                  <th scope="col" class="text-nowrap">{{ $t('ui.payload') }}</th>
                  <th scope="col" class="text-center text-nowrap">{{ $t('ui.action') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="!loading && eventLogs.length === 0">
                  <td colspan="9" class="empty-state-cell">
                    <NoMessage class="log-empty-state"/>
                  </td>
                </tr>
                <tr v-for="(item, key) in eventLogs" :key="key">
                  <td>{{item.auto_id}}</td>
                  <td class="message-id-cell">
                    <Copy :text="item.id" />
                  </td>
                  <td>{{item.channel}}</td>
                  <td><div @click="filter(item.topic)" class="topic-filter" style="cursor: copy">{{item.topic}}</div></td>
                  <td><span class="type-badge">{{ $uiText(item.moodType) }}</span></td>
                  <td class="text-center">
                    <span v-if="item.status == 'success'" class="status-badge status-success">{{ $uiText(item.status) }}</span>
                    <span v-else-if="item.status == 'failed'" class="status-badge status-failed">{{ $uiText(item.status) }}</span>
                    <span v-else-if="item.status == 'published'" class="status-badge status-published">{{ $uiText(item.status) }}</span>
                  </td>
                  <td>
                    <TimeToolTips :past-time="item.addTime" />
                  </td>
                  <td>
                    <More :payload="item.payload" />
                  </td>
                  <td class="text-center text-nowrap action-cell">
                    <RetryIcon @action="retryModal(item)" style="margin: 0 .25rem"/>
                    <EditIcon @action="editModal(item)"/>
                    <DeleteIcon @action="deleteModal(item)" style="margin:0 .25rem;"/>
                    <DetailIcon @action="detailEvent(item)" style="margin:0 .25rem;"/>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <div class="log-toolbar log-toolbar-footer">
        <Pagination :page="page" :total="total" :cursor="cursor" @changePage="changePage"/>
        <select class="form-select form-select-sm page-size-select" :aria-label="$t('ui.recordsPerPage')"
                 @change="changeItem">
          <option :selected="pageSize===10" value="10">{{ $t('ui.10Page') }}</option>
          <option value="20"  :selected="pageSize === 20" >{{ $t('ui.20Page') }}</option>
          <option value="50" :selected="pageSize===50">{{ $t('ui.50Page') }}</option>
          <option value="100" :selected="pageSize===100">{{ $t('ui.100Page') }}</option>
        </select>
      </div>

      </section>

      <!--edit modal-->
      <EditAction :label="infoDetailLabel" :id="showInfoDetail" :data="detail" @action="editInfo"></EditAction>
      <!--edit modal end-->
      <!--retry modal begin-->
      <Action :label="retryLabel" :id="showRetryModal" :data-id="dataId" :warning="$t('retryWarningHtml')" :info="$t('retryInfoHtml')" @action="retryInfo">
        <template #title>
          {{$t('sureRetry')}}
        </template>
      </Action>
      <!--retry modal end-->
      <!--delete modal begin-->
      <Action :label="deleteLabel" :id="showDeleteModal" :data-id="dataId" :warning="$t('deleteRoleWarningHtml')" :info="$t('deleteRoleInfoHtml')" @action="deleteInfo">
        <template #title>
          {{$t('sureDelete')}}
        </template>
      </Action>
      <!--delete modal end-->
    </div>
    <Btoast :id="eventBtoastId" ref="eventRef"/>
    <LoginModal :id="loginId" ref="loginModal"/>

  </div>
</template>
<script setup>
import { ref,reactive,onMounted,toRefs,onUnmounted } from "vue";
import { useRouter,useRoute } from 'vueRouter';
import Pagination from "../../components/pagination.vue";
import RetryIcon from "../../components/icons/retry_icon.vue";
import DeleteIcon from "../../components/icons/delete_icon.vue";
import EditIcon from "../../components/icons/edit_icon.vue";
import DetailIcon from "../../components/icons/detail_icon.vue";
import Search from "./search.vue";
import EditAction from "./editAction.vue";
import Action from "../../components/action.vue";
import Btoast from "../../components/btoast.vue";
import LoginModal from "../../components/loginModal.vue";
import More from "../../components/more.vue";
import TimeToolTips from "../../components/timeToolTips.vue";
import Copy from "../../components/copy.vue";
import Spinner from "../../components/spinner.vue";
import NoMessage from "../../components/noMessage.vue";


const [eventBtoastId,eventRef] = [ref("eventBtoastId"),ref(null)];
const [loginId,loginModal] = [ref("staticBackdrop"),ref("loginModal")];

let data = reactive({
  eventLogs:[],
  page:1,
  pageSize:10,
  total:1,
  cursor:0,
  form:{
    id:"",
    moodType:"",
    status:"",
    topicName:""
  },
  detail:{},
  isFormat:false,
  sseEvent:null,
  infoDetailModal:null,
  retryModal:null,
  deleteModal:null,
  retryItem:{},
  deleteId:"",
  infoDetailLabel:"infoDetailLabel",
  showInfoDetail:"showInfoDetail",
  retryLabel:"retryLabel",
  showRetryModal:"showRetryModal",
  deleteLabel:"deleteLabel",
  showDeleteModal:"showDeleteModal"
})

const [uRouter,route] = [useRouter(),useRoute()];
const [dataId] = [ref("")];

const maskString = ((id)=>{
  return Base.MaskString(id)
})

function deleteModal(item){
  data.deleteId = "";
  dataId.value = "";
  const ele = document.getElementById("showDeleteModal");
  data.deleteModal = new bootstrap.Modal(ele);
  data.deleteModal.show(ele);
  data.deleteId = item._id;
  dataId.value = item._id;
}

// delete log
async function deleteInfo(){

  if(data.deleteId === ""){
    eventRef.value.show("errors.missingId");
    return;
  }
  try {
    let res = await eventApi.Delete(data.deleteId);
    data.deleteModal.hide();
    eventRef.value.show("success");

  }catch (e) {
    eventRef.value.show(e);
  }
}

function retryModal(item){
  data.retryItem = {};
  dataId.value = "";
  const eleRetry = document.getElementById("showRetryModal");
  data.retryModal = new bootstrap.Modal(eleRetry);
  data.retryModal.show(eleRetry);
  data.retryItem = item;
  dataId.value = item._id;
}

// send payload into queue to consume it again
async function retryInfo(){
  data.retryModal.hide();
  if(data.retryItem._id === ""){
    eventRef.value.show("errors.missingId");
    return;
  }
  try{
    let res = await eventApi.Retry(data.retryItem._id,data.retryItem);
    eventRef.value.show("success");
  }catch (e) {
    eventRef.value.show(e);
  }

}
// trigger modal
function editModal(item){

  // sort keys
  data.detail = {
    _id:item._id,
    id:item.id,
    moodType:item.moodType,
    channel:item.channel,
    topic:item.topic,
    consumer:`${item.consumer}`,
    addTime:item.addTime,
    beginTime:item.beginTime,
    endTime:item.endTime,
    executeTime:item.executeTime,
    payload:item.payload,
    pendingRetry:item.pendingRetry,
    priority:item.priority,
    retry:item.retry,
    runTime:item.runTime,
    status:item.status
  };

  const ele = document.getElementById("showInfoDetail");
  data.infoDetailModal = new bootstrap.Modal(ele);
  data.infoDetailModal.show(ele);
}

async function editInfo(item){

  try{
    let res = await eventApi.Edit(item._id,item.payload);
    //if success
    eventRef.value.show("success");
    data.infoDetailModal.hide();

  }catch (e) {
    eventRef.value.show(e);
  }

}

// search feature
async function search(){

  return uRouter.push({
    path:"/admin/log/event",
    query:{
      id:data.form.id,
      status:data.form.status,
      moodType:data.form.moodType,
      topicName:data.form.topicName
    }
  }).then(()=>{
    window.location.reload();
  });
}

const filter = ((topic)=>{
  data.form.topicName = topic;
  search();
})

const urlParams = (()=>{
  const query = {
    page: data.page,
    pageSize: data.pageSize,
    id: data.form.id,
    status: data.form.status,
    moodType: data.form.moodType,
    topicName: data.form.topicName
  }
  const searchParams = new URLSearchParams(query);
	let apiUrl = `events?${searchParams.toString()}`;
  return apiUrl;
})

// paging
async function changePage(page,cursor){
  data.page = page;
  data.cursor = cursor;
  Storage.SetItem("page",page)
  let apiUrl = urlParams();
  initEventSource(apiUrl);
}

function changeItem(e){

  Storage.SetItem("pageSize",e.target.value);
  const query = {
    page:data.page,
    pageSize:e.target.value,
    id: data.form.id,
    status: data.form.status,
    moodType: data.form.moodType,
    topicName: data.form.topicName
  };
  const searchParams = new URLSearchParams(query);
  console.log(searchParams.toString())
	let apiUrl = `events?${searchParams.toString()}`;

  initEventSource(apiUrl);

}

function detailEvent(item){
  uRouter.push("detail/"+item._id);
}

const loading = ref(false);
let loadingTimer = null;

const eventStream = sseApi.CreateScope();
function initEventSource(url) {
  data.sseEvent = eventStream.Connect(url, {
    event: "event_log",
    onEvent: (res) => {
      let body =  JSON.parse(res.data);

      if (body.code === "1004"){
        loginModal.value.error(new Error(body.msg));
          eventStream.Stop();
          return
        }
        clearTimeout(loadingTimer);
        loadingTimer = setTimeout(()=>{
          loading.value = false;
        },500);
        let ndata = body.data.data || [];
        ndata = ndata.map((item,index)=>{
          return {
            ...item,
            auto_id:(data.page-1) * data.pageSize + index + 1
          }
        })

        data.eventLogs = ndata;
        data.page =  body.data.cursor;
        data.total = body.data.total;
    },
  });
}

onMounted(async()=>{

  let [id,status,moodType,topicName] = [route.query.id,route.query.status,route.query.moodType,route.query.topicName];
  data.form = {
    id:id??"",
    status:status??"",
    moodType:moodType??"",
    topicName:topicName??""
  };
  data.page = Storage.GetItem("page")??1;
  loading.value = true;
  let apiUrl = urlParams();
  initEventSource(apiUrl);

})

onUnmounted(()=>{
  Storage.SetItem("page",1);
  Storage.SetItem("pageSize",10);
	eventStream.Stop();
  clearTimeout(loadingTimer);
})

const {eventLogs,form,page,pageSize,total,cursor,detail,retryLabel,showRetryModal,deleteLabel,showDeleteModal,infoDetailLabel,showInfoDetail} = toRefs(data);

</script>
<style scoped>
.event {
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
  .event {
    transition: none;
  }
}
.table tbody .empty-state-cell {
  padding: 0;
  --bs-table-hover-bg: transparent;
}
</style>
