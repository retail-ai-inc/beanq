<template>
  <div class="modal fade" data-bs-keyboard="false" tabindex="-1" :aria-labelledby="label" :id="id">
    <div class="modal-dialog modal-md modal-dialog-centered">
      <div class="modal-content">
        <div class="modal-header">
          <h1 class="modal-title fs-5" :id="label">
            <slot name="title">{{ $t('sureUnlock') }}</slot></h1>
          <button type="button" class="btn-close" data-bs-dismiss="modal" :aria-label="$t('close')"></button>
        </div>
        <div class="modal-body">
          <div class="alert alert-danger" role="alert">
            <div v-html="warning || $t('labels.unlockWarning')" style="font-weight: bold"></div>
            <hr/>
            <div v-html="info || $t('unlockInfoHtml')"></div>
            <b>{{dataId}}</b>
          </div>
          <input
              type="password"
              :id="`input-${id}`"
              class="form-control"
              v-model="dataIdValue"
              :placeholder="$t('ui.pleaseEnterYourPassword')"
              @input="checkInput"
          />
          <div ref="notice" class="notice" style="color: #b02a37;margin-top: .35rem;">
            {{ $uiError(noticeMsg) }}
          </div>
        </div>
        <div class="modal-footer">
          <button type="button" class="btn btn-light" data-bs-dismiss="modal">{{ $t('cancel') }}</button>
          <button type="button" class="btn btn-danger" @click="action" :disabled="disable">{{ $t('ui.yes') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>
<script setup>
import {ref,defineProps,defineEmits,watch} from "vue";

const props = defineProps({
  label:"",
  id:"",
  dataId:"",
  warning:{
    type:String,
    default:""
  },
  info:{
    type:String,
    default:""
  }
})

const [dataIdValue,disable] = [ref(""),ref(true)];
watch(()=>[props.dataId],(n,o)=>{
  dataIdValue.value = "";
  noticeMsg.value = "";
})

const [noticeMsg] = [ref("")];
const checkInput = Base.Debounce (()=>{
  if(dataIdValue.value.length <= 0){
    noticeMsg.value = "";
    disable.value = true;
  }else{
    disable.value = false;
  }
},300);

const emits = defineEmits(['action']);
const action = async function (){

  if(dataIdValue.value.length <= 0){
    noticeMsg.value = "";
    return;
  }
  try{
    let res = await userApi.Check(dataIdValue.value);
    console.log(res)
    if(res !== null){
      noticeMsg.value = "errors.forbidden";
      return;
    }

  }catch (e) {
    noticeMsg.value = e;
    return;
  }
  emits("action");
}
</script>
