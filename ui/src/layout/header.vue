<template>
  <nav class="main-header navbar navbar-expand">
    <button type="button" class="sidebar-toggle" @click="expand" aria-label="Toggle sidebar" :aria-expanded="!data.isSide">
        <svg xmlns="http://www.w3.org/2000/svg" width="100%" height="100%" fill="currentColor" class="bi bi-list" viewBox="0 0 16 16" aria-hidden="true">
          <path fill-rule="evenodd" d="M2.5 12a.5.5 0 0 1 .5-.5h10a.5.5 0 0 1 0 1H3a.5.5 0 0 1-.5-.5zm0-4a.5.5 0 0 1 .5-.5h10a.5.5 0 0 1 0 1H3a.5.5 0 0 1-.5-.5zm0-4a.5.5 0 0 1 .5-.5h10a.5.5 0 0 1 0 1H3a.5.5 0 0 1-.5-.5z"/>
        </svg>
    </button>
    <div class="container-fluid header-content">
      <ul class="navbar-nav header-navigation">
        <li class="nav-item" v-for="(item,key) in nav" :key="key" :class="item.children.length > 0 ? 'dropdown':''">
            <div v-if="item.children.length > 0 ">
              <button type="button" class="nav-link dropdown-toggle" v-if="hasRoles.includes(item.id)" :class="item.tos.indexOf(route) !== -1 ? 'active' : ''" role="button" data-bs-toggle="dropdown" aria-expanded="false">
                {{$t(item.mark)}}
              </button>
              <ul class="dropdown-menu dropdown-menu-color">
                <li v-for="(val,ind) in item.children" :key="ind">
                  <router-link :to="val.to" v-if="val.to && hasRoles.includes(val.id)" class="dropdown-item" :class="route === val.to ? 'active' : ''">
                    {{$t(val.mark)}}
                  </router-link>
                </li>
              </ul>
            </div>
            <div v-else>
              <!--nav no sub-->
              <router-link v-if="item.children.length <= 0 && (hasRoles.includes(item.id))" :to="item.to" class="nav-link" :class="route === item.to ? 'active' : ''">
                {{$t(item.mark)}}
              </router-link>
            </div>
        </li>
      </ul>
      <ul class="navbar-nav header-actions">
        <li class="nav-item dropdown">
          <div >
            <button type="button" class="nav-link dropdown-toggle" role="button" data-bs-toggle="dropdown" aria-expanded="false">
              {{language}}
            </button>
            <ul class="dropdown-menu dropdown-menu-end dropdown-menu-color">
              <li v-for="(val,ind) in hlang" :key="ind">
                <button type="button" class="dropdown-item" :class="language === val.label ? 'active' : ''" @click="action(val)">
                  {{val.label}}
                </button>
              </li>
            </ul>
          </div>
        </li>
        <li class="nav-item">
          <button type="button" class="nav-link logout-button" @click="jump('','Logout')">{{$t("logOut")}}</button>
        </li>
      </ul>
    </div>
  </nav>

</template>

<script setup>

import {useRoute, useRouter} from 'vueRouter';
import {ref, toRefs, onMounted, watch, reactive,defineProps,defineEmits} from "vue";
import i18n from "i18n";
const props = defineProps({
  nav:{},
  hlang:{},
})

const data = reactive({
  nodes: [],
  activeNodeId: "",
  isSide:false,
})
const [lang,nav,langTag] = [ref(props.hlang),ref(props.nav),ref("en")];

const [route,uroute,urouter,language] = [ref("/admin/home"),useRoute(),useRouter(),ref("English")];

const emits = defineEmits(['action']);
const action = function (obj){

  i18n.global.locale.value = obj.flag;
  emits("action",obj);
  language.value = obj.label;
  Storage.SetItem("i18n",obj.flag);
}

function expand(){

  data.isSide = !data.isSide;

  let ele = document.getElementById("sidebar-title");
  ele.style.display = "none";
  let sideWidth = "calc(15vw - 180px)";
  if(!data.isSide){
     sideWidth = "calc(15vw)";
     ele.style.display = "block";
  }
  let sideBarDom = document.getElementsByClassName("main-sidebar")[0];
  sideBarDom.style.width = sideWidth;

  [
      document.getElementsByClassName("content-wrapper")[0],
      document.getElementsByClassName("main-header")[0]
  ].forEach(dm=>{
    dm.style.marginLeft = sideWidth;
  })

}

const hasRoles = ref([]);
onMounted(async () => {

  langTag.value = await Storage.GetItem("i18n") || "en";
  language.value = _.find(props.hlang,(v)=>{
    return v.flag === langTag.value;
  })?.label;

  i18n.global.locale.value = langTag.value;

  try {
    const session = await roleApi.RefreshSession();
    hasRoles.value = session.isRoot
      ? roleApi.TileTree(nav.value).map(item => item.id)
      : roleApi.Permissions();
  } catch (error) {
    hasRoles.value = [];
    console.warn("Unable to load session permissions", error);
  }

  expand();

  route.value = uroute.path;
})

watch(() => uroute.path, (newVal, oldVal) => {
  route.value = newVal;

  document.querySelectorAll('.dropdown-toggle').forEach((toggle) => {
    toggle.setAttribute('aria-expanded', 'false');
  });
  document.querySelectorAll('.dropdown-menu').forEach((menu) => {
    menu.classList.remove('show');
  });
})

async function jump(uri,flag){
  if(flag === "Logout"){
	try { await request.post("auth/logout"); } catch (_) {
      window.alert("Unable to sign out. Please try again.");
      return;
    }
    Storage.Clear();
    urouter.replace("/login");
  }else{
    urouter.push(uri);
  }
}

const {nodes, activeNodeId} = toRefs(data);

</script>

<style scoped>
.main-header {
  --header-text: #cbd5e1;
  --header-accent: #ddd6fe;
  position: relative;
  display: flex;
  align-items: center;
  flex-wrap: nowrap;
  gap: 12px;
  min-height: var(--main-header-height, 60px);
  box-sizing: border-box;
  margin-left: 15vw;
  padding: 10px 20px;
  background: #1e293b;
  border-bottom: 1px solid #334155;
  color: var(--header-text);
  font-size: 0.875rem;
  z-index: 1034;
  transition: margin-left 0.3s ease-in-out;
}

.sidebar-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 36px;
  width: 36px;
  height: 36px;
  padding: 8px;
  border: 1px solid rgba(203, 213, 225, 0.16);
  border-radius: 8px;
  background: transparent;
  color: var(--header-text);
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.header-content {
  flex: 1;
  min-width: 0;
  gap: 16px;
  padding: 0;
}

.header-navigation {
  flex-wrap: wrap;
  gap: 4px;
}

.header-actions {
  flex-shrink: 0;
  align-items: center;
  gap: 8px;
  margin-left: auto;
  padding-left: 16px;
  border-left: 1px solid rgba(203, 213, 225, 0.16);
}

.main-header .nav-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 36px;
  padding: 7px 12px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--header-text);
  font-size: inherit;
  font-weight: 500;
  line-height: 1.5;
  white-space: nowrap;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.main-header .nav-link:hover,
.sidebar-toggle:hover {
  background: rgba(255, 255, 255, 0.07);
  color: #f8fafc;
}

.main-header .nav-link.active,
.main-header .nav-link.show {
  background: rgba(167, 139, 250, 0.16);
  color: var(--header-accent);
}

.main-header .dropdown-toggle::after {
  margin-left: 2px;
  opacity: 0.65;
}

.main-header .logout-button:hover {
  background: rgba(248, 113, 113, 0.1);
  color: #fecaca;
}

.main-header .dropdown-menu {
  min-width: 11rem;
  margin-top: 8px;
  padding: 6px;
  border: 1px solid #e2e8f0;
  border-radius: 10px;
  background: #fff;
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.1);
  font-size: 0.875rem;
}

.main-header .dropdown-item {
  padding: 8px 12px;
  border-radius: 6px;
  color: #475569;
  cursor: pointer;
}

.main-header .dropdown-item:hover,
.main-header .dropdown-item:focus-visible {
  background: #f1f5f9;
  color: #0f172a;
}

.main-header .dropdown-item.active,
.main-header .dropdown-item:active {
  background: #ede9fe;
  color: #6d28d9;
}

.main-header .nav-link:focus-visible,
.sidebar-toggle:focus-visible,
.main-header .dropdown-item:focus-visible {
  outline: 2px solid #a78bfa;
  outline-offset: 2px;
}

@media (max-width: 991.98px) {
  .main-header {
    gap: 8px;
    padding: 8px 12px;
  }

  .main-header .header-content {
    flex-wrap: wrap;
    gap: 8px;
  }

  .header-actions {
    padding-left: 8px;
    gap: 4px;
  }

  .main-header .nav-link {
    padding: 6px 8px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .main-header,
  .main-header .nav-link,
  .sidebar-toggle {
    transition: none;
  }
}
</style>

