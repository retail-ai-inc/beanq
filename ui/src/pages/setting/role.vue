<template>
  <div class="role">
    <header class="event-page-header">
      <div>
        <h5>{{ $t('ui.adminRoles') }}</h5>
        <p>{{ $t('ui.manageAdministratorRolesAndTheirNavigationPermissions') }}</p>
      </div>
      <span class="page-context">{{ $t('ui.administrationRoles') }}</span>
    </header>
    <section class="role-tools" :aria-label="$t('ui.searchAndManageRoles')">
      <div class="role-search">
        <label for="formId">{{ $t('ui.roleName') }}</label>
        <input type="text" class="form-control" id="formId" name="formId" v-model="nameInput" :placeholder="$t('ui.searchByRoleName')">
      </div>
      <div class="search-action"><button type="submit" class="btn btn-primary" @click="SearchByAccount">{{ $t('search') }}</button></div>
      <div class="add-action"><button type="button" class="btn btn-primary" @click="addRoleModal">{{$t('add')}}</button></div>
    </section>

    <Spinner v-if="loading" class="log-loading-state"/>
    <div v-else>
      <NoMessage v-if="roles.length <= 0" class="log-empty-state">
        <template #content="{content}">
        {{ $t('ui.thereIsNoRolePleaseCreateOne') }}
        </template>
      </NoMessage>
      <div v-else>
        <section class="event-results" :aria-label="$t('ui.adminRoleList')">
        <div class="log-toolbar">
          <div class="results-heading">
            <h6>{{ $t('ui.administratorRoles') }}</h6>
            <span>{{ $t('ui.valueOnThisPage', { value0: roles.length }) }}</span>
          </div>
          <Pagination :page="page" :total="total" :cursor="cursor" @changePage="changePage"/>
        </div>
        <div class="table-responsive">
        <table class="table table-hover align-middle mb-0">
          <thead>
          <tr>
            <th scope="col" class="w-table-number">#</th>
            <th scope="col" class="col-2 text-center">{{ $t('ui.id') }}</th>
            <th scope="col" class="text-center">{{ $t('ui.name') }}</th>
            <th scope="col" class="col-4 text-center">{{ $t('ui.detail') }}</th>
            <th scope="col" class="text-end">{{ $t('ui.action') }}</th>
          </tr>
          </thead>
          <tbody>
          <tr v-for="(item, key) in roles" :key="key">
            <td>{{key+1}}</td>
            <td class="text-center record-id">{{item._id}}</td>
            <td class="text-center role-name-cell">{{item.name}}</td>
            <td class="text-center">
          <span class="d-inline-block text-truncate role-detail">
            {{item.detail}}
          </span>
            </td>
            <td class="text-end text-nowrap action-cell">
              <EditIcon @action="editUserModal(item)" />
              <DeleteIcon @action="deleteUserModal(item)" style="margin:0 .25rem;" />
            </td>
          </tr>
          </tbody>

        </table>
        </div>
        <div class="log-toolbar log-toolbar-footer">
          <Pagination :page="page" :total="total" :cursor="cursor" @changePage="changePage"/>
        </div>
        </section>
      </div>
    </div>

    <!--add user modal-->
    <div class="modal fade role-editor" id="addRoleDetail" data-bs-keyboard="false" tabindex="-1" aria-labelledby="addRoleDetailLabel">
      <div class="modal-dialog modal-lg">
        <div class="modal-content">
          <div class="modal-header">
            <h1 class="modal-title fs-5" id="addRoleDetailLabel">
              {{ $t(accountReadOnly ? 'labels.editRole' : 'labels.addRole') }}
            </h1>
            <button type="button" class="btn-close" data-bs-dismiss="modal" :aria-label="$t('close')"></button>
          </div>
          <div class="modal-body">
            <div class="mb-3">
              <label for="nameInput" class="form-label role-name-label">{{ $t('ui.roleName308') }}
                <input
                    type="text"
                    class="form-control"
                    id="nameInput"
                    @blur="checkValid"
                    v-model="roleForm.name"
                    :readonly="accountReadOnly == true ? 'readonly': false"
                    :disabled="accountReadOnly === true ? 'disabled': false"
                    :placeholder="$t('ui.pleaseInputARoleName')"
                />
              </label>

              <div class="invalid-feedback">
                {{ $t('ui.pleaseInputARoleName310') }}
              </div>
            </div>
            <div class="mb-3">
              <label class="form-label">{{ $t('ui.roles') }}</label>
              <tree class="permission-tree" :nodes="nodes" :checkedIds="roleForm.roles" @choose="chooseNode"/>
            </div>
          </div>
          <div class="modal-footer">
            <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">{{$t('close')}}</button>
            <button type="button" class="btn btn-primary" @click="addRole" v-if="accountReadOnly == false">{{$t('add')}}</button>
            <button type="button" class="btn btn-primary" @click="editRole" v-else>{{$t('edit')}}</button>
            <div class="invalid-feedback">{{ $uiError(serverError) }}</div>
          </div>
        </div>
      </div>
    </div>
    <!--add user modal end-->

    <Action :label="deleteLabel" :id="showDeleteModal" :data-id="roleId" :warning="$t('deleteRoleWarningHtml')" :info="$t('deleteRoleInfoHtml')" @action="deleteRole">
      <template #title="{title}">
        {{ $t('ui.areYouSureYouWantToDeleteTheRole') }}
      </template>
    </Action>
    <Btoast :id="id" ref="toastRef">
    </Btoast>
    <LoginModal :id="loginId" ref="loginModal"/>
  </div>
</template>
<script setup>
import { ref,onMounted,watch,computed } from "vue";
import DeleteIcon from "../components/icons/delete_icon.vue";
import EditIcon from "../components/icons/edit_icon.vue";
import Pagination from "../components/pagination.vue";
import Action from "../components/action.vue";
import Btoast from "../components/btoast.vue";
import Tree from "../components/tree.vue";
import LoginModal from "../components/loginModal.vue";
import Spinner from "../components/spinner.vue";
import NoMessage from "../components/noMessage.vue";


const nav = computed(()=>{
  return Nav;
})

const [deleteLabel,delModal,showDeleteModal,account] = [ref("deleteLabel"),ref(null),ref("showDeleteModal"),ref("")];
const [id,toastRef] = [ref("userToast"),ref(null)];
const [roles,accountReadOnly,addRoleDetail] = [ref([]),ref(false),ref(null)];
const [page,pageSize,cursor,total] = [ref(1),ref(10),ref(0),ref(0)];
const [nameInput,roleId] = [ref(""),ref("")];
const roleForm = ref({name:"",roles:[]});
const serverError = ref(null);
const nodes = ref(Nav);
const [loginId,loginModal] = [ref("staticBackdrop"),ref("loginModal")];
const loading = ref(false);


async function roleList(){
  loading.value = true;
  try {
    let res = await roleApi.List(page.value,pageSize.value,nameInput.value);

    roles.value = res.data ?? [];
    cursor.value = res.cursor;
    total.value = res.total ;
    setTimeout(()=>{
      loading.value = false;
    },800)
  }catch (e) {
    if(e.status === 401){
      loginModal.value.error(new Error(e));
      return
    }
    toastRef.value.show(e);
  }

}

onMounted( ()=>{
  roleList();
  const ele = document.getElementById("addRoleDetail");
  ele.addEventListener('hidden.bs.modal', () => {
    roleForm.value = {};
    accountReadOnly.value = false;
  });

});

const tileNodes = computed(()=>{
  return roleApi.TileTree(nodes.value);
})

const ids = ref([]);
function getChild(id){
    let a = _.filter(tileNodes.value,function (v) {
      return v.pid === id;
    })
    for(let i=0;i<a.length;i++){
      ids.value.push(a[i].id);
      getChild(a[i].id);
    }
}
function getParent(pid){
  let a = _.filter(tileNodes.value,function (v) {
    return v.id === pid;
  })
  for(let i=0;i<a.length;i++){
    ids.value.push(a[i].id);
    getParent(a[i].pid);
  }
}
const lastIds = ref([]); // ids result,from last checked
function chooseNode(event){

  let id = event.target.getAttribute("id");
  let isChecked = event.target.checked;

  let obj = _.find(tileNodes.value,function (v) {
    return v.id === parseInt(id);
  })

  ids.value = [];
  getParent(parseInt(id));
  getChild(parseInt(id));

  if(isChecked === false){
    //cancel  checked
    let lids = lastIds.value;

    if(!_.has(obj,"children")){
      _.remove(lids,(x)=> x === parseInt(id));
    }else{
      for(let i = 0;i < ids.value.length;i++){
        let ind = _.findIndex(lids,(x)=>x === ids.value[i]);
        if(ind !== -1){
          _.pullAt(lids,ind);
        }
      }
    }
    lastIds.value = lids;
  }else{
    lastIds.value.push(...ids.value);
  }
  let resultIds = [];
  for(let i = 0;i < lastIds.value.length;i++){
    resultIds.push(lastIds.value[i]);
    let obj = _.find(tileNodes.value,function (v) {
      return v.id === lastIds.value[i];
    })
    if(obj.pid > 0){
      resultIds.push(obj.pid);
    }
  }
  roleForm.value.roles = _.uniq(resultIds);
}

function SearchByAccount(){
  roleList();
}

function changePage(page,cursor){
  page.value = page;
  cursor.value = cursor;
  Storage.SetItem("page",page);

  roleList();
}

function checkValid(e){

  let currentElement = document.querySelector('#nameInput');
  let parentElement = currentElement.parentNode;
  let nextSiblingOfParent = parentElement.nextElementSibling;
  nextSiblingOfParent.style.display = "none";

  if(roleForm.value.name === ""){
    nextSiblingOfParent.style.display = "block";
  }

}

function addRoleModal(){
  const ele = document.getElementById("addRoleDetail");
  addRoleDetail.value = new bootstrap.Modal(ele);
  addRoleDetail.value.show(ele);
}

async function addRole(e){
  Storage.SetItem("roleId",roleApi.GetId("Setting.Role.Add"));
  let next = e.currentTarget.nextElementSibling;
  try {
    let res = await roleApi.Add(roleForm.value);
    next.style.display = "none";
    addRoleDetail.value.hide();
    toastRef.value.show("success");
    await roleList();
  }catch (e) {
    if(e.status === 401){
      loginModal.value.error(new Error(e));
      return
    }
    next.style.display = "block";
    serverError.value = e;
    toastRef.value.show(e);
  }

}

async function editRole(){

  let res = await roleApi.Edit(roleId.value,roleForm.value);
  addRoleDetail.value.hide();
  toastRef.value.show("success");
  await roleList();
}

function deleteUserModal(item){
  account.value = "";
  roleId.value = "";
  const ele = document.getElementById("showDeleteModal");
  delModal.value = new bootstrap.Modal(ele);
  delModal.value.show(ele);
  account.value  = item._id;
  roleId.value = item._id;
}

async function deleteRole(){
  delModal.value.hide();
  try {
    let res = await roleApi.Delete(roleId.value);
    toastRef.value.show("success");
    await roleList()
  }catch (e) {
    if(e.status === 401){
      loginModal.value.error(new Error(e));
      return
    }
    toastRef.value.show(e);
  }
}

function editUserModal(item){
  roleForm.value = item;
  accountReadOnly.value = true;
  roleId.value = item._id;
  const ele = document.getElementById("addRoleDetail");

  addRoleDetail.value = new bootstrap.Modal(ele);
  addRoleDetail.value.show(ele);

}

</script>

<style scoped>
.role {
  transition: opacity 0.5s ease;
  opacity: 1;
}

.event-content {
  padding: 0;
}

.event-page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1.5rem;
}

.event-page-header h5 {
  margin: 0 0 0.375rem;
  font-size: 1.25rem;
  font-weight: 600;
}

.event-page-header p {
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

.event-results {
  margin-top: 1.5rem;
  border: 1px solid #e2e8f0;
  border-radius: 0.75rem;
  background: #fff;
  box-shadow:
    0 -1px 4px rgba(0, 0, 0, 0.025),
    0 2px 4px rgba(0, 0, 0, 0.03),
    0 0 2px rgba(0, 0, 0, 0.018);
}

.log-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 0.75rem;
  padding: 1rem 1.25rem;
}

.results-heading {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.625rem;
  margin-right: auto;
}

.results-heading h6 {
  margin: 0;
  font-size: 1rem;
  font-weight: 600;
}

.results-heading > span {
  color: #6c757d;
  font-size: 0.75rem;
}

.log-toolbar-footer {
  border-top: 1px solid #edf0f3;
}

.page-size-select {
  flex: 0 0 auto;
  width: 112px;
  min-height: 34px;
  border-color: #e2e8f0;
  border-radius: 6px;
  color: #475569;
  font-size: 0.8125rem;
  cursor: pointer;
}

.log-toolbar :deep(.pagination) {
  flex-wrap: wrap;
  margin-bottom: 0;
}

.log-toolbar :deep(.page-link) {
  --bs-pagination-padding-x: 0.625rem;
  --bs-pagination-padding-y: 0.375rem;
  --bs-pagination-font-size: 0.8125rem;
  --bs-pagination-color: #64748b;
  --bs-pagination-border-color: #e2e8f0;
  --bs-pagination-hover-color: #0d6efd;
  --bs-pagination-hover-bg: #f8f9fb;
  --bs-pagination-hover-border-color: #e2e8f0;
  --bs-pagination-active-bg: #eff6ff;
  --bs-pagination-active-color: #0d6efd;
  --bs-pagination-active-border-color: #bfdbfe;
}

.table {
  --bs-table-border-color: #edf0f3;
  --bs-table-hover-bg: rgba(13, 110, 253, 0.035);
  font-size: 0.875rem;
}

.table thead {
  --bs-table-bg: #f8f9fb;
  --bs-table-color: #64748b;
}

.table thead th {
  padding: 0.625rem 1rem;
  border-top: 1px solid #edf0f3;
  font-size: 0.75rem;
  font-weight: 600;
  white-space: nowrap;
}

.table tbody td {
  padding: 0.875rem 1rem;
  vertical-align: middle;
  font-variant-numeric: tabular-nums;
}

.table tr > :first-child {
  padding-left: 1.25rem;
}

.table tr > :last-child {
  padding-right: 1.25rem;
}

.table tbody tr:last-child > * {
  border-bottom-width: 0;
}

.action-cell :deep(.btn) {
  --bs-btn-color: #64748b;
  --bs-btn-bg: transparent;
  --bs-btn-border-color: #e2e8f0;
  --bs-btn-hover-color: #0d6efd;
  --bs-btn-hover-bg: #eff6ff;
  --bs-btn-hover-border-color: #bfdbfe;
  --bs-btn-active-color: #0d6efd;
  --bs-btn-active-bg: #dbeafe;
  --bs-btn-active-border-color: #bfdbfe;
  border-radius: 6px;
}

.action-cell :deep(.btn-danger) {
  --bs-btn-color: #b4545e;
  --bs-btn-hover-color: #dc3545;
  --bs-btn-hover-bg: #fff1f2;
  --bs-btn-hover-border-color: #fecdd3;
  --bs-btn-active-color: #dc3545;
  --bs-btn-active-bg: #ffe4e6;
  --bs-btn-active-border-color: #fecdd3;
}

.action-cell :deep(.btn:focus-visible) {
  outline: 2px solid #0d6efd;
  outline-offset: 2px;
}

@media (max-width: 767.98px) {
  .event-page-header {
    align-items: flex-start;
    flex-direction: column;
  }

  .log-toolbar {
    padding: 0.875rem;
  }

  .results-heading {
    flex-basis: 100%;
  }
}

@media (prefers-reduced-motion: reduce) {
  .role {
    transition: none;
  }
}
.table tbody .empty-state-cell {
  padding: 0;
  --bs-table-hover-bg: transparent;
}

.row-number,
.record-id {
  color: #64748b;
}

.record-id {
  font-family: var(--bs-font-monospace);
  font-size: 0.8125rem;
  white-space: nowrap;
}

.role-name-cell {
  font-weight: 500;
}


.role-tools {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto auto;
  align-items: end;
  gap: 0.875rem;
  margin-bottom: 1.5rem;
  padding: 1.25rem;
  border: 1px solid #e9ecef;
  border-radius: 0.75rem;
  background: #f8f9fb;
}

.role-search {
  max-width: 36rem;
  min-width: 0;
}

.role-search label {
  display: block;
  margin-bottom: 0.375rem;
  color: #64748b;
  font-size: 0.75rem;
  font-weight: 500;
}

.role-tools .form-control,
.role-editor .form-control,
.role-editor .form-select {
  min-height: 38px;
  border-color: #e2e8f0;
  border-radius: 6px;
  color: #475569;
  font-size: 0.875rem;
}

.role-tools .form-control::placeholder {
  color: #94a3b8;
}

.role-tools .form-control:focus,
.role-editor .form-control:focus,
.role-editor .form-select:focus {
  border-color: #93c5fd;
  box-shadow: 0 0 0 3px rgba(13, 110, 253, 0.08);
}

.role-tools .btn,
.role-editor .modal-footer .btn {
  min-height: 38px;
  padding: 0.375rem 1.125rem;
  border-radius: 6px;
  font-size: 0.875rem;
  font-weight: 500;
}

.search-action .btn {
  --bs-btn-color: #0d6efd;
  --bs-btn-bg: #fff;
  --bs-btn-border-color: #bfdbfe;
  --bs-btn-hover-color: #0a58ca;
  --bs-btn-hover-bg: #eff6ff;
  --bs-btn-hover-border-color: #93c5fd;
}

.add-action {
  padding-left: 0.875rem;
  border-left: 1px solid #e2e8f0;
}

.role-detail {
  max-width: 16rem;
  color: #64748b;
  vertical-align: middle;
}

.role-editor .modal-content {
  border: 1px solid #e2e8f0;
  border-radius: 0.875rem;
}

.role-editor .modal-header {
  padding: 1.125rem 1.5rem;
  border-bottom-color: #edf0f3;
  border-radius: calc(0.875rem - 1px) calc(0.875rem - 1px) 0 0;
  background: #f8f9fb;
}

.role-editor .modal-title {
  font-weight: 600;
}

.role-editor .modal-body {
  padding: 1.5rem;
}

.role-editor .form-label {
  color: #475569;
  font-size: 0.8125rem;
  font-weight: 500;
}

.role-editor .form-check {
  margin-top: 0.375rem;
}

.role-editor .modal-footer {
  padding: 1rem 1.5rem;
  border-top-color: #edf0f3;
  background: #f8f9fb;
  border-radius: 0 0 calc(0.875rem - 1px) calc(0.875rem - 1px);
}

.role-editor .modal-footer .btn-secondary {
  --bs-btn-bg: #fff;
  --bs-btn-color: #475569;
  --bs-btn-border-color: #e2e8f0;
  --bs-btn-hover-bg: #f1f5f9;
  --bs-btn-hover-color: #334155;
  --bs-btn-hover-border-color: #cbd5e1;
}

@media (max-width: 575.98px) {
  .role-tools {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    padding: 1rem;
  }

  .role-search {
    grid-column: 1 / -1;
    max-width: none;
  }

  .role-tools .btn {
    width: 100%;
  }

  .add-action {
    padding-left: 0;
    border-left: 0;
  }

  .role-editor .modal-body {
    padding: 1rem;
  }
}

.role-name-label {
  display: block;
  width: 100%;
  max-width: 32rem;
}

.role-name-label .form-control {
  margin-top: 0.375rem;
}

.role-editor :deep(.permission-tree) {
  padding: 0.875rem;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  background: #f8f9fb;
}

.role-editor :deep(.role-tree ul) {
  margin: 0;
  padding-left: 1.25rem;
  list-style: none;
}

.role-editor :deep(.permission-tree > ul) {
  padding-left: 0;
}

.role-editor :deep(.tree-item) {
  padding: 0.375rem 0.25rem;
  color: #475569;
  font-size: 0.875rem;
  overflow-wrap: anywhere;
}

.role-editor :deep(.tree-item > div) {
  margin-top: 0.375rem;
  margin-left: 0.625rem;
  border-left: 1px solid #e2e8f0;
}

.role-editor :deep(.tree-item > input) {
  width: 16px;
  height: 16px;
  margin: 0 0.5rem 0 0.25rem;
  accent-color: #0d6efd;
  vertical-align: -3px;
  cursor: pointer;
}

.role-editor :deep(.tree-item > input:focus-visible) {
  outline: 2px solid #93c5fd;
  outline-offset: 2px;
}

.role-editor :deep(.tree-item > label) {
  color: #475569;
  font-weight: 400;
}
</style>