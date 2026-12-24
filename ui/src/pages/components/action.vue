<template>
  <div class="modal fade" data-bs-keyboard="false" tabindex="-1" :aria-labelledby="label" :id="id">
    <div class="modal-dialog modal-md modal-dialog-centered">
      <div class="modal-content">
        <div class="modal-header">
          <h1 class="modal-title fs-5" :id="label">
            <slot name="title">{{$t('sureDelete')}}</slot></h1>
          <button type="button" class="btn-close" data-bs-dismiss="modal" :aria-label="$t('close')"></button>
        </div>
        <div class="modal-body">
          <div class="alert alert-danger" role="alert">
            <div v-html="warning || $t('deleteRoleWarningHtml')" style="font-weight: bold"></div>
            <hr/>
            <div v-html="info || $t('deleteRoleInfoHtml')"></div>
            <b>{{dataId}}</b>
          </div>
          <input
              type="text"
              :id="`input-${id}`"
              class="form-control"
              v-model="dataIdValue"
              :placeholder="$t('confirmationIdentifierPlaceholder')"
              @input="checkInput"
          />
          <div ref="notice" class="notice" style="color: #b02a37;margin-top: .35rem;">
            {{noticeMsg ? $t(noticeMsg) : ''}}
          </div>
        </div>
        <div class="modal-footer">
          <button type="button" class="btn btn-light" data-bs-dismiss="modal">{{$t('cancel')}}</button>
          <button type="button" class="btn btn-danger" @click="action" :disabled="disable">{{$t('confirm')}}</button>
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
const action = function (){

  if(dataIdValue.value.length <= 0){
    noticeMsg.value = "";
    return;
  }
  if(dataIdValue.value !== props.dataId){
    noticeMsg.value = "identifierMismatch";
    return;
  }
  emits("action");
}
</script>
