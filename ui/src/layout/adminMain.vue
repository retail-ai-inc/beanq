<template>
  <LockScreen v-if="locked" />
  <div v-else class="wrapper">
    <HeaderLayout :hlang="hlang" :nav="nav" @action="action"></HeaderLayout>
    <SidebarLayout></SidebarLayout>
    <ContentLayout></ContentLayout>
  </div>
  <En/>
  <Ja/>
</template>

<script setup>
import {ref,onMounted,onUnmounted} from "vue";
import LockScreen from "./lockScreen.vue";
const locked = ref(IdleLock.IsLocked());
const unsubscribe = IdleLock.Subscribe(value => { locked.value = value; });
onUnmounted(unsubscribe);

import HeaderLayout from "./header.vue";
import SidebarLayout from "./sidebar.vue";
import ContentLayout from "./content.vue";
import En from "./i18n/en.vue";
import Ja from "./i18n/ja.vue";

const [nav,hlang,] = [ref(Nav),ref(Langs)];

function action(item){

}

onMounted(()=>{

})

</script>

<style scoped>
.wrapper {
  --main-header-height: 60px;
}
</style>