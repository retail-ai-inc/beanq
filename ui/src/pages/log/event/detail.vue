<template>
  <div class="event-detail container-fluid">
    <div class="detail-header">
      <div>
        <span class="detail-eyebrow">MESSAGE / EVENT</span>
        <h5>Event details</h5>
        <p>Inspect the complete message record and execution metadata.</p>
      </div>
      <GoBackButton />
    </div>

    <section class="detail-card" aria-label="Event details">
      <div v-if="Object.keys(detail).length === 0" class="detail-empty">
        Loading event details...
      </div>
      <div v-else class="detail-fields">
        <div v-for="(item, key) in detail" :key="key" class="detail-field" :class="{ 'detail-field-payload': key === 'Payload' }">
          <div class="detail-label">{{ key }}</div>
          <pre v-if="key === 'Payload'" class="payload-panel"><code>{{ formatPayload(item) }}</code></pre>
          <div v-else class="detail-value">{{ item }}</div>
        </div>
      </div>
    </section>

    <Btoast :id="id" ref="toastRef" />
    <LoginModal :id="noticeId" ref="loginModal"/>
  </div>
</template>
<script setup>

import {ref,onMounted} from "vue";
import { useRoute } from 'vueRouter';
import GoBackButton from "../../components/goBackButton.vue";
import Btoast from "../../components/btoast.vue";
import LoginModal from "../../components/loginModal.vue";


const [id,toastRef] = [ref("userToast"),ref(null)];
const [noticeId,loginModal] = [ref("staticBackdrop"),ref("loginModal")];
let detail = ref({});

function formatPayload(value) {
  if (value === null || value === undefined) {
    return "";
  }
  if (typeof value !== "string") {
    return JSON.stringify(value, null, 2);
  }
  try {
    return JSON.stringify(JSON.parse(value), null, 2);
  } catch (_) {
    return value;
  }
}

async function getDetail(paramid){
  try {
	let res = await request.get(`events/${paramid}`);
    console.log(res);
    let {_id,id,addTime,channel,executeTime,logType,maxLen,moodType,payload,topic,priority,retry,timeToRun,status,runTime} = res;

    detail.value = {
      "Object Id":_id,
      "Message Id":id,
      "Max Length":maxLen,
      "Log Type":logType,
      "Mood Type":moodType,
      "Channel":channel,
      "Topic":topic,
      "Payload":payload,
      "Add Time":addTime,
      "Execute Time":executeTime,
      "Priority":priority,
      "Retry":retry,
      "Status":status
    };
    if(status === "success" || status === "failed"){
      Object.assign(detail.value,{"Time To Run":timeToRun,"Run Time":`${runTime}s`})
    }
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

const uRoute = useRoute();

onMounted( ()=>{
   getDetail(uRoute.params.id)
})


</script>
<style scoped>
.event-detail {
  padding: 0;
}

.detail-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1.5rem;
}

.detail-eyebrow {
  color: #64748b;
  font-size: .7rem;
  font-weight: 700;
  letter-spacing: .12em;
}

.detail-header h5 {
  margin: .35rem 0 .375rem;
  color: #1e293b;
  font-size: 1.25rem;
  font-weight: 600;
}

.detail-header p {
  margin: 0;
  color: #64748b;
  font-size: .875rem;
}

.detail-card {
  overflow: hidden;
  border: 1px solid #e2e8f0;
  border-radius: .75rem;
  background: #fff;
  box-shadow: 0 2px 8px rgba(15, 23, 42, .04);
}

.detail-fields {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.detail-field {
  min-width: 0;
  padding: 1rem 1.25rem;
  border-bottom: 1px solid #edf0f3;
}

.detail-field:nth-child(odd) {
  border-right: 1px solid #edf0f3;
}

.detail-field-payload {
  grid-column: 1 / -1;
}

.detail-label {
  margin-bottom: .4rem;
  color: #64748b;
  font-size: .72rem;
  font-weight: 700;
  letter-spacing: .04em;
  text-transform: uppercase;
}

.detail-value {
  min-height: 1.5rem;
  color: #334155;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}

.payload-panel {
  max-height: 28rem;
  margin: 0;
  padding: 1rem;
  overflow: auto;
  border: 1px solid #e2e8f0;
  border-radius: .5rem;
  background: #0f172a;
  color: #e2e8f0;
  font-size: .8rem;
  line-height: 1.55;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.detail-empty {
  padding: 3rem 1.25rem;
  color: #64748b;
  text-align: center;
}

@media (max-width: 767.98px) {
  .detail-header {
    flex-direction: column;
  }

  .detail-fields {
    grid-template-columns: 1fr;
  }

  .detail-field:nth-child(odd) {
    border-right: 0;
  }

  .detail-field-payload {
    grid-column: auto;
  }
}
</style>
