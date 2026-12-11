<template>
  <div ref="editor"></div>
</template>

<script setup>
import {ref,defineProps,defineEmits,onMounted,onUnmounted,watch} from "vue";
import {formatPayload} from "../../utils/payload.mjs";

const props = defineProps({
  data: {}
});
const emits = defineEmits(["getValue"]);
const editor = ref(null);
let codeMirrorInstance = null;
let codeTimer = null;

onMounted(()=>{
  codeTimer = setTimeout(()=>{
    codeMirrorInstance = CodeMirror(editor.value, {
      mode: "javascript",
      lineNumbers: true,
      theme: "dracula",
      value: formatPayload(props.data, 3)
    });
    codeMirrorInstance.on("change", ()=>{
      // The API stores payload as a string, including when it contains JSON.
      emits("getValue", codeMirrorInstance.getValue());
    });
  }, 500);
});

watch(()=>props.data, (value)=>{
  if (codeMirrorInstance) {
    codeMirrorInstance.setValue(formatPayload(value, 3));
  }
});

onUnmounted(()=>{
  clearTimeout(codeTimer);
  codeMirrorInstance = null;
});
</script>
