<template>
    <div class="container-fluid" style="padding: 1.5rem">

      <table class="table table-striped" style="table-layout: fixed">
        <thead>
        <tr>
          <th scope="col" style="width:8%">{{ $t('ui.id') }}</th>
          <th scope="col" style="width:8%">{{ $t('ui.topic') }}</th>
          <th scope="col" style="width:10%">{{ $t('ui.registeredat') }}</th>
          <th scope="col" style="width:8%">{{ $t('ui.priority') }}</th>
          <th scope="col" style="width:6%">{{ $t('channel') }}</th>
          <th scope="col" style="width:10%">{{ $t('ui.topic') }}</th>
          <th scope="col" style="width:35%">{{ $t('ui.payload') }}</th>
        </tr>
        </thead>
        <tbody class="table-body">
        <tr v-if="queueDetail.length === 0">
          <th scope="row" colspan="7" style="text-align: center;font-weight: normal">
            {{ $t('noMsg') }}
          </th>
        </tr>
        <tr v-else v-for="(item, key) in queueDetail" :key="key">
          <th scope="row">
            {{item.ID}}
          </th>
          <td>{{ item.Values.topic }}</td>
          <td>{{item.Values.addTime}}</td>
          <td>{{item.Values.priority}}</td>
          <td>{{ item.Values.channel }}</td>
          <td>{{item.Values.topic}}</td>
          <td>{{item.Values.payload}}</td>
        </tr>
        </tbody>
      </table>
      <LoginModal :id="loginId" ref="loginModal"/>
    </div>

</template>
<script setup>

import {ref,reactive,toRefs,onMounted,onUnmounted} from "vue";
import { useRoute,useRouter } from 'vueRouter';
import cfg  from "config";
import LoginModal from "../components/loginModal.vue";

let data = reactive({
  queueDetail:[],
  sseEvent:null,
});
const [loginId,loginModal] = [ref("staticBackdrop"),ref("loginModal")];

const uRoute = useRoute();
let id = uRoute.params.id;

const queueStream = sseApi.CreateScope();
function initEventSource() {
	let apiUrl = `queues/${encodeURIComponent(id)}/stream`;
  data.sseEvent = queueStream.Connect(apiUrl, {
    event: "queue_detail",
    onEvent: (res) => {
      let body =  JSON.parse(res.data);
      if (body.code === "1004"){
        loginModal.value.error(new Error(body.msg));
          queueStream.Stop();
          return
        }

      data.eventLogs = body.data || [];
    },
  });
}

onMounted( async ()=>{
  initEventSource();
})

onUnmounted(()=>{
	queueStream.Stop();
})
const {queueDetail} = toRefs(data);
</script>
