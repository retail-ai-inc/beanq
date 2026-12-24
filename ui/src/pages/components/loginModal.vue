<template>
  <div>
    <div ref="modalElement" class="modal" :id="id" data-bs-backdrop="static" data-bs-keyboard="false" tabindex="-1" :aria-labelledby="`${id}Label`" aria-hidden="true">
      <div class="modal-dialog modal-dialog-centered">
        <div class="modal-content">
          <div class="modal-header">
            <h1 class="modal-title fs-5" :id="`${id}Label`">Your login session has expired.</h1>
          </div>
          <div class="modal-body" style="padding: 2.5rem 0;text-align: center">
            <button type="button" class="btn btn-primary" @click="reLogin">{{$t('reLogin')}}</button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
<script setup>
import {ref,defineProps,defineExpose,onBeforeUnmount,onMounted} from "vue";
import { useRouter } from 'vueRouter';

const props = defineProps({
  id:"",
})

const modalElement = ref(null);
let noticeModal = null;

const [uRouter] = [useRouter()];
const reLogin=(()=>{
  noticeModal?.hide();
  const redirect = rememberLoginRedirect(uRouter.currentRoute.value.fullPath);
  Storage.Clear();
  uRouter.replace({path:"/login", query: redirect ? {redirect} : {}});
})
onMounted(()=>{
  noticeModal = new bootstrap.Modal(modalElement.value);
})
onBeforeUnmount(()=>{
  // Without a fade transition, hide finishes before Vue removes the element.
  // This also restores scrolling and removes the backdrop on automatic redirects.
  noticeModal?.hide();
  noticeModal?.dispose();
  noticeModal = null;
})

function error(err){
  if (!modalElement.value?.isConnected || uRouter.currentRoute.value.path === "/login") return;
  noticeModal?.show();
}
defineExpose({
  error
})
</script>
