<template>
    <div>
      <Pagination :page="page" :total="total" :cursor="cursor" @changePage="changePage"/>

        <table class="table table-striped" style="table-layout: fixed">
            <thead>
                <tr>
                    <th scope="col" style="width:8%">{{ $t('ui.id') }}</th>
                    <th scope="col" style="width:8%">{{ $t('ui.ttlS') }}</th>
                    <th scope="col" style="width:10%">{{ $t('ui.registeredat') }}</th>
                    <th scope="col" style="width:8%">{{ $t('ui.processingtime') }}</th>
                    <th scope="col" style="width:6%">{{ $t('channel') }}</th>
                    <th scope="col" style="width:10%">{{ $t('ui.topic') }}</th>
                    <th scope="col" style="width:35%">{{ $t('ui.payload') }}</th>
                    <th scope="col" style="width:6%">{{ $t('ui.action') }}</th>
                </tr>
            </thead>
            <tbody class="table-body">
                <tr v-for="(item, key) in logs" :key="key">
                    <th scope="row">
                      <router-link to="" class="nav-link text-muted" v-on:click="detailSuccess(item)">{{item.id}}</router-link>
                    </th>
                    <td>{{ item.expireTime }}</td>
                    <td>{{item.addTime}}</td>
                    <td>{{item.runTime}}</td>
                    <td>{{ item.channel }}</td>
                    <td>{{item.topic}}</td>
                    <td>{{item.payload}}</td>
                    <td>
                      <div class="btn-group" role="group" :aria-label="$t('ui.buttonGroupWithNestedDropdown')">
                        <div class="btn-group" role="group">
                          <button type="button" class="btn btn-primary dropdown-toggle" data-bs-toggle="dropdown" aria-expanded="false">
                            {{ $t('ui.actions') }}
                          </button>
                          <ul class="dropdown-menu">
                            <li v-if="canDeleteLogs()"><a class="dropdown-item" @click="options('delete',item.key)">{{ $t('delete') }}</a></li>
                            <li v-if="canRetryLogs()"><a class="dropdown-item" @click="options('retry',item.key)">{{ $t('retry') }}</a></li>
                            <li><a class="dropdown-item" @click="options('archive',item.key)">{{ $t('ui.archive') }}</a></li>
                          </ul>
                        </div>
                      </div>
                    </td>
                </tr>
            </tbody>
        </table>


      <Pagination :page="page" :total="total" :cursor="cursor" @changePage="changePage"/>

    </div>
</template>
  
  
<script setup>

import { reactive,toRefs,onMounted,onUnmounted } from "vue";
import { useRouter } from 'vueRouter';
import Pagination from "../components/pagination.vue";

const canDeleteLogs = () => roleApi.HasPermission(42);
const canRetryLogs = () => roleApi.HasPermission(43);

let pageSize = 10;
let data = reactive({
  logs:[],
  page:1,
  total:1,
  cursor:0
})

// success logs
function getLog(page,pageSize,cursor){
  return request.get("logs",{"params":{"type":"success","page":page,"pageSize":pageSize,"cursor":cursor}});
}

onMounted(async ()=>{
  let logs = await getLog(data.page,10,data.cursor);
  data.logs = {...logs.data.data};
  data.total = Math.ceil(logs.data.total/pageSize);
  data.cursor = logs.data.cursor;
})

// click pagination
async function changePage(page,cursor){
  let logs = await getLog(page,10,cursor);
  data.logs = {...logs.data.data};
  data.total = Math.ceil(logs.data.total / 10);
  data.page = page;
  data.cursor = logs.data.cursor;

}

async function options(optType,id){
  switch (optType){
    case "delete":
	  await request.delete(`logs/${encodeURIComponent(id)}`, {params:{msgType:"success"}}).then(res=>{
        getLog(data.page,10,data.cursor);
      }).catch(err=>{
        console.error(err)
      })
    case "retry":
	  await request.post(`logs/${id}/retry`,{msgType:"success"}).then(res=>{
        getLog(data.page,10,data.cursor);
      }).catch(err=>{
        console.error(err)
      })
    case "archive":

    default:


  }
}

const uRouter = useRouter();
function detailSuccess(item){
  uRouter.push("detail/"+item.id+"/success");
}

const {logs,page,total,cursor} = toRefs(data);

</script>
  
<style scoped>
.table .table-body th,.table .table-body td{
  vertical-align: middle;
}
.table-body tr td{
  overflow: visible !important;
}
.table .text-success-emphasis {
    color: var(--bs-green) !important;
}

.table .text-danger-emphasis {
    color: var(--bs-danger) !important;
}
.table-body tr td{
  word-break:break-all;overflow:hidden;
}
.dropdown-menu .dropdown-item{cursor: pointer}
</style>
