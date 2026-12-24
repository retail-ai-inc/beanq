<template>
  <div class="d-flex">
    <span class="d-block text-truncate" style="max-width: 8rem;">
      <Copy :text="payload" :is-mask="false"/>
    </span>
    <a tabindex="0"
       class="link-primary"
       role="button"
       data-bs-toggle="popover"
       data-bs-trigger="focus"
       data-bs-placement="top"
       data-bs-custom-class="custom-popover"
       ref="popoverRef"
       style="font-size: 0.9rem;margin-left: .2rem">{{ $t('ui.more') }}</a>
  </div>
</template>
<script setup>
import {ref,defineProps,onMounted,onUnmounted,watch} from "vue";
import {formatPayload} from "../../utils/payload.mjs";
import Copy from "./copy.vue";
const props = defineProps({
  payload:{
    type:String,
    required:true,
    default:""
  },
})

const popoverRef = ref(null);

let popover = null;

function payloadContent() {
  const pre = document.createElement("pre");
  const code = document.createElement("code");
  code.textContent = formatPayload(props.payload);
  pre.appendChild(code);
  return pre;
}

onMounted(()=>{
  popover = new bootstrap.Popover(popoverRef.value,{
    html:true,
    trigger:"focus",
    title:() => uiT("ui.payload"),
    content:payloadContent()
  });
});

watch(()=>[props.payload, uiLocale()], ()=>{
  popover?.setContent({
    ".popover-header": uiT("ui.payload"),
    ".popover-body": payloadContent()
  });
});

onUnmounted(()=>{
  popover?.dispose();
  popover = null;
});

</script>
<style scoped></style>