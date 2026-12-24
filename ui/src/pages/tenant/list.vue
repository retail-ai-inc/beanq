<template>
  <div class="tenant">
    <header class="tenant-page-header">
      <div>
        <h5>{{ $t('ui.tenants') }}</h5>
        <p>{{ $t('ui.manageTenantIdentitiesAndTheirMongoDBAndRedisConnections') }}</p>
      </div>
      <span class="page-context">{{ $t('ui.administrationTenants') }}</span>
    </header>
    <div class="tenant-layout">
      <div class="tenant-sidebar">
        <div class="tenant-list-heading">
          <div>
            <h6>{{ $t('ui.tenantDirectory') }}</h6>
            <span>{{ $t('ui.valueLoaded', { value0: tenants.length }) }}</span>
          </div>
          <button type="button" class="btn btn-primary btn-sm" @click="addTenant">{{ $t('ui.addTenant') }}</button>
        </div>
        <ul class="list-group list-group-flush tenant-list">
          <li class="list-group-item d-flex flex-row justify-content-between align-items-center tenant-list-item"
              :class="{active: currentUuid === item.id}" v-for="(item,key) in tenants" :key="key" >
            <button type="button" class="tenant-code" @click="chooseTenant(item.id)"
               :class="currentUuid === item.id ? 'text-white' : 'text-primary'" style="cursor: pointer;margin:0">{{item.code}}</button>

            <a class="btn tenant-delete" href="javascript:;" @click="deleteTenantConfirm(item)"
               style="padding:.245rem .45rem;"
               data-bs-toggle="tooltip"
               data-bs-placement="top"
               :data-bs-title="$t('delete')"
               ref="deleteRef">
              <div class="icon-button" style="width: 1.125rem;height: 1.425rem;">
                <svg xmlns="http://www.w3.org/2000/svg" width="100%" height="100%" fill="currentColor" class="bi bi-trash" viewBox="0 0 16 16">
                  <path d="M5.5 5.5A.5.5 0 0 1 6 6v6a.5.5 0 0 1-1 0V6a.5.5 0 0 1 .5-.5zm2.5 0a.5.5 0 0 1 .5.5v6a.5.5 0 0 1-1 0V6a.5.5 0 0 1 .5-.5zm3 .5a.5.5 0 0 0-1 0v6a.5.5 0 0 0 1 0V6z"/>
                  <path fill-rule="evenodd" d="M14.5 3a1 1 0 0 1-1 1H13v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V4h-.5a1 1 0 0 1-1-1V2a1 1 0 0 1 1-1H6a1 1 0 0 1 1-1h2a1 1 0 0 1 1 1h3.5a1 1 0 0 1 1 1v1zM4.118 4 4 4.059V13a1 1 0 0 0 1 1h6a1 1 0 0 0 1-1V4.059L11.882 4H4.118zM2.5 3V2h11v1h-11z"/>
                </svg>
              </div>
            </a>

          </li>
        </ul>
      </div>
      <div class="tenant-editor">
        <div class="row">
          <div class="col">
            <section class="tenant-panel">
              <header class="panel-heading">
                <h6>{{ $t('ui.basic') }}</h6>
                <p>{{ $t('ui.tenantIdentification') }}</p>
              </header>
              <div class="panel-body">
            <div class="tenant-fields">
              <div class="col-3 mb-3">
                <label for="tenant-code" class="form-label">{{ $t('ui.code') }}<span class="text-danger">*</span></label>
                <input class="form-control" id="tenant-code" :placeholder="$t('ui.tenantCode')" v-model="code" />
              </div>
            </div>

            
              </div>
            </section>
            <section class="tenant-panel">
              <header class="panel-heading">
                <h6>Mongo</h6>
                <p>{{ $t('ui.databaseConnectionAndTransportSecurity') }}</p>
              </header>
              <div class="panel-body">

            <div class="tenant-fields">
              <div class="col-3 mb-3">
                  <label for="mongo-host" class="form-label">{{ $t('ui.host') }}</label>
                  <input class="form-control" id="mongo-host" :placeholder="$t('ui.hostPlaceholder')" v-model="mongo.host" />
              </div>
              <div class="col-3 mb-3">
                  <label for="mongo-gcp-host" class="form-label">{{ $t('ui.gcpHost') }}</label>
                  <input class="form-control" id="mongo-gcp-host" :placeholder="$t('ui.gcpHost')" v-model="mongo.gcpHost" />
              </div>
              <div class="col-3 mb-3">
                  <label for="mongo-port" class="form-label">{{ $t('ui.port') }}</label>
                  <input class="form-control" id="mongo-port" placeholder="27017" v-model="mongo.port" />
              </div>
              <div class="col-3 mb-3">
                  <label for="mongo-name" class="form-label">{{ $t('ui.dbName') }}</label>
                  <input class="form-control" id="mongo-name" placeholder="tenant-xxxxx-trial" v-model="mongo.name" />
              </div>
              <div class="col-3 mb-3">
                  <label for="mongo-user-name" class="form-label">{{ $t('ui.dbUsername') }}</label>
                  <input class="form-control" id="mongo-user-name" :placeholder="$t('ui.username')" v-model="mongo.userName" />
              </div>
              <div class="col-3 mb-3">
                  <label for="mongo-user-pwd" class="form-label">{{ $t('ui.dbPassword') }}</label>
                  <input class="form-control" id="mongo-user-pwd" :placeholder="$t('lockPassword')" v-model="mongo.userPwd" />
              </div>
              <div class="col-12 mt-2">
                <div class="card tls-panel">
                  <div class="card-body">
                    <div class="d-flex align-items-start justify-content-between gap-3">
                      <div>
                        <h6 class="card-title mb-1">SSL</h6>
                        <p class="text-body-secondary small mb-0">{{ $t('ui.secureTheMongoConnectionWithTLS') }}</p>
                      </div>
                      <div class="form-check form-switch mb-0">
                        <input class="form-check-input" type="checkbox" role="switch" id="mongo-ssl" v-model="mongo.ssl.on" />
                        <label class="form-check-label visually-hidden" for="mongo-ssl">{{ $t('ui.enableMongoSSL') }}</label>
                      </div>
                    </div>
                    <div v-if="mongo.ssl.on" class="row g-3 mt-1 pt-3 border-top">
                      <div class="col-md-3">
                        <div class="form-check form-switch">
                          <input class="form-check-input" type="checkbox" role="switch" id="mongo-ssl-verify" v-model="mongo.ssl.verifyCertificate" />
                          <label class="form-check-label" for="mongo-ssl-verify">{{ $t('ui.verifyCertificate') }}</label>
                        </div>
                      </div>
                      <div class="col-md-3">
                        <div class="form-check form-switch">
                          <input class="form-check-input" type="checkbox" role="switch" id="mongo-ssl-hot-reload" v-model="mongo.ssl.hotReload" />
                          <label class="form-check-label" for="mongo-ssl-hot-reload">{{ $t('ui.hotReload') }}</label>
                        </div>
                      </div>
                      <div class="col-md-6">
                        <label for="mongo-ssl-cert-file" class="form-label">{{ $t('ui.certificateAuthorityFile') }}</label>
                        <input class="form-control" id="mongo-ssl-cert-file" placeholder="/path/to/ca.pem" v-model.trim="mongo.ssl.certFile" />
                        <div class="form-text">{{ $t('ui.absolutePathToTheCACertificateFile') }}</div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
            
              </div>
            </section>
            <section class="tenant-panel">
              <header class="panel-heading">
                <h6>Redis</h6>
                <p>{{ $t('ui.queueConnectionAndTransportSecurity') }}</p>
              </header>
              <div class="panel-body">
            <div class="tenant-fields">
              <div class="col mb-3">
                  <label for="redis-host" class="form-label">{{ $t('ui.host') }}</label>
                  <input class="form-control" id="redis-host" placeholder="127.0.0.1" v-model="redis.host" />
              </div>
              <div class="col mb-3">
                  <label for="redis-gcp-host" class="form-label">{{ $t('ui.gcpHost') }}</label>
                  <input class="form-control" id="redis-gcp-host" :placeholder="$t('ui.gcpHost')" v-model="redis.gcpHost" />
              </div>
              <div class="col mb-3">
                  <label for="redis-port" class="form-label">{{ $t('ui.port') }}</label>
                  <input class="form-control" id="redis-port" placeholder="6379" v-model="redis.port" />
              </div>
              <div class="col mb-3">
                  <label for="redis-pwd" class="form-label">{{ $t('lockPassword') }}</label>
                  <input class="form-control" id="redis-pwd" :placeholder="$t('lockPassword')" v-model="redis.pwd" />
              </div>
              <div class="col-12 mt-2">
                <div class="card tls-panel">
                  <div class="card-body">
                    <div class="d-flex align-items-start justify-content-between gap-3">
                      <div>
                        <h6 class="card-title mb-1">SSL</h6>
                        <p class="text-body-secondary small mb-0">{{ $t('ui.secureTheRedisConnectionWithTLS') }}</p>
                      </div>
                      <div class="form-check form-switch mb-0">
                        <input class="form-check-input" type="checkbox" role="switch" id="redis-ssl" v-model="redis.ssl.on" />
                        <label class="form-check-label visually-hidden" for="redis-ssl">{{ $t('ui.enableRedisSSL') }}</label>
                      </div>
                    </div>
                    <div v-if="redis.ssl.on" class="row g-3 mt-1 pt-3 border-top">
                      <div class="col-md-3">
                        <div class="form-check form-switch">
                          <input class="form-check-input" type="checkbox" role="switch" id="redis-ssl-verify" v-model="redis.ssl.verifyCertificate" />
                          <label class="form-check-label" for="redis-ssl-verify">{{ $t('ui.verifyCertificate') }}</label>
                        </div>
                      </div>
                      <div class="col-md-3">
                        <div class="form-check form-switch">
                          <input class="form-check-input" type="checkbox" role="switch" id="redis-ssl-hot-reload" v-model="redis.ssl.hotReload" />
                          <label class="form-check-label" for="redis-ssl-hot-reload">{{ $t('ui.hotReload') }}</label>
                        </div>
                      </div>
                      <div class="col-md-6">
                        <label for="redis-ssl-cert-file" class="form-label">{{ $t('ui.certificateAuthorityFile') }}</label>
                        <input class="form-control" id="redis-ssl-cert-file" placeholder="/path/to/ca.pem" v-model.trim="redis.ssl.certFile" />
                        <div class="form-text">{{ $t('ui.absolutePathToTheCACertificateFile') }}</div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
            
              </div>
            </section>
            <div class="tenant-save-bar">
              <span>{{ $t('ui.tenantConfiguration') }}</span>
              <button type="button" class="btn btn-primary" @click="updateTenantConfig">{{ $t('ui.update') }}</button>
            </div>

          </div>
          </div>
      </div>

      <!--add tenant Modal begin-->
      <div class="modal fade tenant-modal"
           id="staticBackdrop"
           data-bs-backdrop="static"
           data-bs-keyboard="false"
           tabindex="-1"
           aria-labelledby="staticBackdropLabel"
           aria-hidden="true">
        <div class="modal-dialog modal-dialog-centered">
          <div class="modal-content">
            <div class="modal-header">
              <h1 class="modal-title fs-5" id="staticBackdropLabel">{{ $t('ui.tenantCode') }}</h1>
              <button type="button" class="btn-close" data-bs-dismiss="modal" :aria-label="$t('close')"></button>
            </div>
            <div class="modal-body">
              <input class="form-control" id="tenant-modal-name" :placeholder="$t('ui.tenantCode')" v-model="tenantModal.tenantCode.value" />
              <p class="text-body-secondary">{{ $t('ui.thisWillBeUsedToUniquelyIdentifyARetailer') }}</p>
            </div>
            <div class="modal-footer">
              <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">{{ $t('close') }}</button>
              <button type="button" class="btn btn-primary" @click="doAddTenant">{{ $t('ui.submit') }}</button>
            </div>
          </div>
        </div>
      </div>
      <!--add tenant Modal end-->


    </div>
    <Action
        :label="deleteTenantLabel"
        :id="showTenantDeleteModal"
        :data-id="dataTenantId"
        :warning="$t('deleteRoleWarningHtml')"
        :info="$t('labels.tenantDeleteInfo')"
        @action="deleteTenantInfo">
      <template #title="{title}">
        {{ $t('ui.areYouWillDeleteThisTenant') }}
      </template>
    </Action>
    <Btoast :id="toastId" ref="toastRef"></Btoast>
    <LoginModal :id="noticeId" ref="loginModal"/>
  </div>
</template>
<script setup>
import {ref,reactive,toRefs,onMounted} from "vue";
import i18n from "i18n";
import Btoast from "../components/btoast.vue";
import LoginModal from "../components/loginModal.vue";
import Action from "../components/action.vue";

let tenant = reactive({
  id:"",
  code:"",
  mongo:{
    host:"",
    gcpHost:"",
    port:27017,
    name:"",
    userName:"",
    userPwd:"",
    ssl:createSSLConfig()
  },
  redis:{
    host:"",
    gcpHost:"",
    port:6379,
    pwd:"",
    ssl:createSSLConfig()
  }
});


function createSSLConfig(ssl = {}) {
  return {
    on:false,
    verifyCertificate:false,
    hotReload:false,
    certFile:"",
    ...ssl
  };
}

function assignTenant(data) {
  Object.assign(tenant,data,{
    mongo:{...tenant.mongo,...data.mongo,ssl:createSSLConfig(data.mongo?.ssl)},
    redis:{...tenant.redis,...data.redis,ssl:createSSLConfig(data.redis?.ssl)}
  });
}

let config = reactive({
  deleteTenantLabel:"deleteTenantLabel",
  showTenantDeleteModal:"showTenantDeleteModal",
  dataTenantId:"",
  id:"",
  info:""
});

const currentUuid = ref("");
const tenants = ref([]);
const tenantModal = {add:ref(null),tenantCode:ref(""),currentId:ref("")};
const [noticeId,loginModal] = [ref("configBackdrop"),ref("loginModal")];
const [toastId,toastRef] = [ref("toast-" + Math.random().toString(36)),ref("toastRef")]

onMounted(async ()=>{

  await getTenants();

})

async function getTenants(){

  try{
	let res = await tenantApi.List(1,10,"","")
	const rows = res.rows || [];

    if(rows.length > 0){
      tenants.value = rows;
      assignTenant(rows[0]);
      currentUuid.value = rows[0].id;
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

const chooseTenant = async (id)=>{

  currentUuid.value = id;
  try{
    let res = await tenantApi.Get(id);
    assignTenant(res);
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

const updateTenantConfig=async ()=>{

  try {
    await tenantApi.Update(currentUuid.value,tenant);
    toastRef.value.show("success");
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

const addTenant = async ()=>{

  tenantModal.add.value = new bootstrap.Modal(document.getElementById("staticBackdrop"));
  tenantModal.add.value.show();

}

const doAddTenant = async ()=>{

   let res = await tenantApi.Add({code:tenantModal.tenantCode.value});
   tenantModal.currentId.value = res.id;
   await getTenants();
   tenantModal.add.value.hide();
   tenant = {id:res.id,code:tenantModal.tenantCode.value,mongo:{},redis:{}};

}

const deleteTenantConfirm= async (item)=>{

    config.deleteTenantLabel = "Delete Tenant";
    config.showTenantDeleteModal = "showTenantDeleteModal";
    config.dataTenantId = item.code;
    const ele = document.getElementById("showTenantDeleteModal");
    config.deleteTenantModal = new bootstrap.Modal(ele);
    config.deleteTenantModal.show(ele);
    config.dataTenantId = item.code;
    config.id = item.id;

}
const deleteTenantInfo = async ()=>{
  try {

    await tenantApi.Delete(config.id);
    await getTenants();
    toastRef.value.show("success");
    config.deleteTenantModal.hide();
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
const {id,code,mongo,redis} = toRefs(tenant);
const{deleteTenantLabel,showTenantDeleteModal,dataTenantId,info} = toRefs(config);

</script>
<style scoped>
.tenant-page-header,
.tenant-list-heading,
.tenant-save-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
}

.tenant-page-header {
  margin-bottom: 1.5rem;
}

.tenant-page-header h5 {
  margin: 0 0 0.375rem;
  font-size: 1.25rem;
  font-weight: 600;
}

.tenant-page-header p {
  margin: 0;
  color: #6c757d;
  font-size: 0.875rem;
}

.page-context {
  padding: 0.375rem 0.625rem;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  color: #64748b;
  font-size: 0.75rem;
  white-space: nowrap;
}

.tenant-layout {
  display: grid;
  grid-template-columns: minmax(240px, 0.8fr) minmax(0, 2.2fr);
  align-items: start;
  gap: 1.25rem;
}

.tenant-sidebar,
.tenant-panel {
  min-width: 0;
  border: 1px solid #e2e8f0;
  border-radius: 0.75rem;
  background: #fff;
  box-shadow:
    0 -1px 4px rgba(0, 0, 0, 0.025),
    0 2px 4px rgba(0, 0, 0, 0.03),
    0 0 2px rgba(0, 0, 0, 0.018);
}

.tenant-list-heading,
.panel-heading {
  padding: 1rem 1.25rem;
  border-bottom: 1px solid #edf0f3;
  border-radius: calc(0.75rem - 1px) calc(0.75rem - 1px) 0 0;
  background: #f8f9fb;
}

.tenant-list-heading {
  flex-wrap: wrap;
  gap: 0.75rem;
}

.tenant-list-heading h6,
.panel-heading h6 {
  margin: 0;
  font-size: 0.875rem;
  font-weight: 600;
}

.tenant-list-heading span,
.panel-heading p {
  display: block;
  margin: 0.25rem 0 0;
  color: #6c757d;
  font-size: 0.75rem;
}

.tenant-list {
  gap: 0.375rem;
  padding: 0.5rem;
}

.tenant-list .tenant-list-item {
  gap: 0.625rem;
  padding: 0.625rem 0.75rem;
  border: 1px solid transparent;
  border-radius: 7px;
  background: #fff;
}

.tenant-list .tenant-list-item:hover {
  background: #f8f9fb;
}

.tenant-list .tenant-list-item.active {
  border-color: #dbeafe;
  background: #eff6ff;
}

.tenant-code {
  flex: 1;
  min-width: 0;
  padding: 0;
  border: 0;
  background: transparent;
  text-align: left;
  font-size: 0.875rem;
  font-weight: 500;
  overflow-wrap: anywhere;
}

.tenant-list-item.active .tenant-code {
  color: #0d6efd !important;
}

.tenant-code:focus-visible,
.tenant-delete:focus-visible {
  outline: 2px solid #93c5fd;
  outline-offset: 3px;
}

.tenant-delete {
  flex-shrink: 0;
  border: 1px solid transparent;
  border-radius: 6px;
  color: #b4545e;
}

.tenant-delete:hover {
  border-color: #fecdd3;
  background: #fff1f2;
  color: #dc3545;
}

.tenant-editor {
  min-width: 0;
}

.tenant-editor > .row {
  margin: 0;
}

.tenant-editor > .row > .col {
  min-width: 0;
  padding: 0;
}

.tenant-panel {
  margin-bottom: 1.25rem;
}

.panel-body {
  padding: 1.25rem;
}

.tenant-fields {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 1rem;
}

.tenant-fields > [class*="col"] {
  width: auto;
  min-width: 0;
  margin: 0 !important;
  padding: 0;
}

.tenant-fields > .col-12 {
  grid-column: 1 / -1;
}

.form-label {
  margin-bottom: 0.375rem;
  color: #64748b;
  font-size: 0.8125rem;
  font-weight: 500;
}

.form-control {
  min-height: 38px;
  border-color: #e2e8f0;
  border-radius: 6px;
  color: #475569;
  font-size: 0.875rem;
}

.form-control::placeholder {
  color: #94a3b8;
}

.form-control:focus {
  border-color: #93c5fd;
  box-shadow: 0 0 0 3px rgba(13, 110, 253, 0.08);
}

.tls-panel {
  border: 1px solid #e9ecef;
  border-radius: 8px;
  background: #f8f9fb;
}

.tls-panel .card-body {
  padding: 1rem;
}

.tls-panel .card-title {
  font-size: 0.875rem;
  font-weight: 600;
}

.tls-panel .small,
.form-text {
  font-size: 0.75rem;
  line-height: 1.6;
}

.tls-panel .form-check-label {
  color: #475569;
  font-size: 0.8125rem;
}

.tls-panel .border-top {
  border-color: #e2e8f0 !important;
}

.tls-panel .form-check-input {
  cursor: pointer;
}

.tenant-save-bar {
  padding: 1rem 1.25rem;
  border: 1px solid #e9ecef;
  border-radius: 0.75rem;
  background: #f8f9fb;
}

.tenant-save-bar > span {
  color: #6c757d;
  font-size: 0.75rem;
}

.tenant .btn-primary,
.tenant-modal .btn-secondary {
  min-height: 36px;
  padding: 0.375rem 0.875rem;
  border-radius: 6px;
  font-size: 0.8125rem;
  font-weight: 500;
}

.tenant-save-bar .btn {
  min-width: 112px;
}

.tenant-modal .modal-content {
  border: 1px solid #e2e8f0;
  border-radius: 0.875rem;
}

.tenant-modal .modal-header,
.tenant-modal .modal-footer {
  padding: 1rem 1.25rem;
  border-color: #edf0f3;
  background: #f8f9fb;
}

.tenant-modal .modal-header {
  border-radius: calc(0.875rem - 1px) calc(0.875rem - 1px) 0 0;
}

.tenant-modal .modal-footer {
  border-radius: 0 0 calc(0.875rem - 1px) calc(0.875rem - 1px);
}

.tenant-modal .modal-title {
  font-weight: 600;
}

.tenant-modal .modal-body {
  padding: 1.25rem;
}

.tenant-modal .modal-body p {
  margin: 0.75rem 0 0;
  font-size: 0.8125rem;
  line-height: 1.7;
}

.tenant-modal .btn-secondary {
  --bs-btn-bg: #fff;
  --bs-btn-color: #475569;
  --bs-btn-border-color: #e2e8f0;
  --bs-btn-hover-bg: #f1f5f9;
  --bs-btn-hover-color: #334155;
  --bs-btn-hover-border-color: #cbd5e1;
}

@media (max-width: 991.98px) {
  .tenant-layout {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 575.98px) {
  .tenant-page-header {
    align-items: flex-start;
    flex-direction: column;
  }

  .tenant-fields {
    grid-template-columns: minmax(0, 1fr);
  }

  .panel-body,
  .tenant-list-heading,
  .panel-heading {
    padding: 1rem;
  }
}
</style>
