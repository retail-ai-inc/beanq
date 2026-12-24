<template>
    <div>
        <table class="table table-striped">
            <thead>
                <tr>
                    <th scope="col">{{ $t('ui.key') }}</th>
                    <th scope="col">{{ $t('ui.ttlS') }}</th>
                    <th scope="col">{{ $t('ui.addtime') }}</th>
                  <th scope="col">{{ $t('ui.runtime') }}</th>
                  <th scope="col">{{ $t('ui.group') }}</th>
                  <th scope="col">{{ $t('ui.queue') }}</th>
                    <th scope="col">{{ $t('ui.payload') }}</th>
                    <th scope="col">{{ $t('ui.action') }}</th>
                </tr>
            </thead>
            <tbody>
                <tr v-for="(item, key) in logs" :key="key">
                    <th scope="row">{{ item.key }}</th>
                    <td>{{ item.ttl }}</td>
                  <td>{{item.addTime}}</td>
                  <td>{{item.runTime}}</td>
                    <td>{{ item.group }}</td>
                  <td>{{item.queue}}</td>
                    <td>{{ item.payload }}</td>
                    <td>
                        <button type="button" class="btn btn-danger btn-sm" style="font-size: .5rem;margin:0 .5rem">{{ $t('delete') }}</button>
                        <button type="button" class="btn btn-success btn-sm" style="font-size: .5rem;margin:0 .5rem">{{ $t('retry') }}</button>
                      <button type="button" class="btn btn-info btn-sm" style="font-size: .5rem;margin:0 .5rem">{{ $t('ui.archive') }}</button>
                    </td>
                </tr>
            </tbody>
        </table>
    </div>
</template>
  
  
<script setup>

import { reactive,onMounted,onUnmounted } from "vue";

const logs = reactive([])
function getLog(){
  return request.get("log");
}
onMounted(async ()=>{
  let data = await getLog();
  Object.assign(logs,data.data);

})
</script>
  
<style scoped>
.table .text-success-emphasis {
    color: var(--bs-green) !important;
}

.table .text-danger-emphasis {
    color: var(--bs-danger) !important;
}
</style>
  
  