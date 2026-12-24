<template>
    <div>
      <Pagination :page="page" :total="total" :cursor="cursor" @changePage="changePage"/>
        <table class="table table-striped">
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
            <tbody>
            <tr v-for="(item, key) in logs" :key="key">
              <th scope="row">
                <router-link to="" class="nav-link text-muted" v-on:click="detail(item)">{{item.id}}</router-link>
              </th>
              <td>{{ item.expireTime }}</td>
              <td>{{item.addTime}}</td>
              <td>{{item.runTime}}</td>
              <td>{{ item.channel }}</td>
              <td>{{item.topic}}</td>
              <td>
                <div style="height: 3rem;overflow: hidden;white-space: nowrap;width: 36rem;text-overflow: ellipsis;">
                {{item.payload}}
                </div>
              </td>
              <td>
                <div class="btn-group" role="group" :aria-label="$t('ui.buttonGroupWithNestedDropdown')">
                  <div class="btn-group" role="group">
                    <button type="button" class="btn btn-primary dropdown-toggle" data-bs-toggle="dropdown" aria-expanded="false">
                      {{ $t('ui.actions') }}
                    </button>
                    <ul class="dropdown-menu">
                      <li v-if="canDeleteLogs()"><a class="dropdown-item" @click="options('delete',item)">{{ $t('delete') }}</a></li>
                      <li v-if="canRetryLogs()"><a class="dropdown-item" @click="options('retry',item)">{{ $t('retry') }}</a></li>
                      <li><a class="dropdown-item" @click="options('archive',item.id)">{{ $t('ui.archive') }}</a></li>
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

import { useRouter } from 'vueRouter';
import { reactive,toRefs,onMounted,onUnmounted } from "vue";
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

function getErrLog(page,pageSize,cursor){
  return request.get("logs",{"params":{"type":"error","page":page,"pageSize":pageSize,"cursor":cursor}});
}

const uRouter = useRouter();
function detail(item){
  uRouter.push("detail/"+item.id+"/fail");
}

onMounted(async ()=>{

  let logs = await getErrLog(data.page,10,data.cursor);
  data.logs = {...logs.data.data};
  data.total = Math.ceil(logs.data.total/pageSize);
  data.cursor = logs.data.cursor;

})

// click pagination
async function changePage(page,cursor){
  let logs = await getErrLog(page,10,cursor);

  data.logs = {...logs.data.data};
  data.total = Math.ceil(logs.data.total / 10);
  data.page = page;
  data.cursor = logs.data.cursor;

}

async function options(optType,param){

  switch (optType){
    case "delete":
	  await request.delete(`logs/${encodeURIComponent(param.Score)}`, {"params":{msgType:"fail"}}).then(res=>{

        let logs = getErrLog(data.page,10,0);

        data.logs = {...logs.data.data};
        data.total = Math.ceil(logs.data.total / 10);
        data.page = page;
        data.cursor = logs.data.cursor;

      }).catch(err=>{
        console.error(err)
      })
          break;
    case "retry":
	  await request.post(`logs/${param.id}/retry`,{msgType:"fail"}).then(res=>{
        getErrLog(data.page,10,data.cursor);
      }).catch(err=>{
        console.error(err)
      })
          break;
    case "archive":

    default:


  }
}

const {logs,page,total,cursor} = toRefs(data);
</script>
  
<style scoped>
.table .text-success-emphasis {
    color: var(--bs-green) !important;
}

.table .text-danger-emphasis {
    color: var(--bs-danger) !important;
}
</style>
