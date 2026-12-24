<template>
  <div class="modal fade" :id="id" data-bs-keyboard="false" tabindex="-1" :aria-labelledby="label">
    <div class="modal-dialog modal-lg">
      <div class="modal-content">
        <div class="modal-header">
          <h1 class="modal-title fs-5" :id="label">
            <slot name="title">{{ $t('ui.editPayload') }}</slot>
          </h1>
          <button type="button" class="btn-close" data-bs-dismiss="modal" :aria-label="$t('close')"></button>
        </div>
        <div class="modal-body">
          <div class="mb-3 row" v-for="(item,key) in data" :key="key">
            <div :for="key" class="col-md-3 col-form-label" style="font-weight: bold" >{{ $uiField(key) }}</div>
            <div class="col-md-9" style="display: flex;flex-direction: column;justify-content: center">
              <div v-if="key === 'payload'" :id="key">
                <CodeMirrorEditor :data="item" @getValue="getV"/>
              </div>
              <div v-else :id="key">
                <pre style="margin:0"><code>{{ ['Status', 'Mood Type', 'Log Type', 'status', 'moodType', 'logType'].includes(key) ? $uiText(item) : item }}</code></pre>
              </div>
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">{{$t("close")}}</button>
          <button type="button" class="btn btn-primary" @click="action">{{$t("edit")}}</button>
        </div>
      </div>
    </div>
  </div>
</template>
<script setup>
import {defineProps,defineEmits,ref,watch} from "vue";
import CodeMirrorEditor from "../../components/CodeMirrorEditor.vue";

const props = defineProps({
  label:"",
  id:"",
  data:{}
})

const [localData] = [ref(null)];

watch(()=>props.data, ()=>{
  localData.value = null;
});

const emits = defineEmits(['action']);
const action = function (){
    emits("action", {...props.data, payload: localData.value ?? props.data.payload});
}

function getV(data){
  localData.value = data;
}

</script>
<style scoped>

</style>
