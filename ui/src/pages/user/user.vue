<template>
  <div class="user">
    <header class="event-page-header">
      <div>
        <h5>{{ $t('ui.adminUsers') }}</h5>
        <p>{{ $t('ui.manageAdministratorAccountsRolesAndAccountAccess') }}</p>
      </div>
      <span class="page-context">{{ $t('ui.administrationUsers') }}</span>
    </header>
    <section class="user-tools" :aria-label="$t('ui.searchAndManageUsers')">
      <div class="account-search">
        <label for="formId">{{ $t('ui.account') }}</label>
        <input type="text" class="form-control" id="formId" name="formId" v-model="accountInput" :placeholder="$t('ui.searchByAccount')">
      </div>
      <div class="search-action"><button type="submit" class="btn btn-primary" @click="SearchByAccount">{{$t('search')}}</button></div>
      <div class="add-action"><button type="button" class="btn btn-primary" @click="addUserModal">{{$t('add')}}</button></div>
    </section>

    <Spinner v-if="loading" class="log-loading-state"/>
    <div v-else>
      <NoMessage v-if="users.length <= 0" class="log-empty-state">
        <template #content="{content}">
          {{ $t('ui.thereIsNoAdminPleaseCreateOne') }}
        </template>
      </NoMessage>
      <div v-else>
        <section class="event-results" :aria-label="$t('ui.adminUserList')">
        <div class="log-toolbar">
          <div class="results-heading">
            <h6>{{ $t('ui.administratorAccounts') }}</h6>
            <span>{{ $t('ui.valueOnThisPage', { value0: users.length }) }}</span>
          </div>
          <Pagination :page="page" :total="total" :cursor="cursor" @changePage="changePage"/>
        </div>
        <div class="table-responsive">
        <table class="table table-hover align-middle mb-0">
          <thead>
          <tr>
            <th scope="col" class="w-table-number">#</th>
            <th scope="col" class="text-center">{{ $t('ui.id') }}</th>
            <th scope="col" class="text-center">{{ $t('ui.account') }}</th>
            <th scope="col" class="text-center">{{ $t('ui.active') }}</th>
            <th scope="col" class="text-center">{{ $t('ui.type') }}</th>
            <th scope="col" class="col-4 text-center">{{ $t('ui.detail') }}</th>
            <th scope="col" class="col-2 text-center">{{ $t('ui.action') }}</th>
          </tr>
          </thead>
          <tbody>
          <tr v-for="(item, key) in users" :key="key">
            <td>{{key+1}}</td>
            <td class="text-center record-id">{{item._id}}</td>
            <td class="text-center account-cell">{{item.account}}</td>
            <td class="text-center">
              <span class="user-status" :class="item.active == 1 ? 'green' : 'red'">{{ $t(item.active == '1' ? 'ui.active' : 'labels.locked') }}</span>
            </td>
            <td class="text-center"><span class="user-type">{{ $uiText(item.type) }}</span></td>
            <td class="text-center">
          <span class="d-inline-block text-truncate account-detail">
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
    <div class="modal fade user-editor" id="addUserDetail" data-bs-keyboard="false" tabindex="-1" aria-labelledby="addUserDetailLabel">
      <div class="modal-dialog modal-lg">
        <div class="modal-content">
          <div class="modal-header">
            <h1 class="modal-title fs-5" id="addUserDetailLabel">
              {{ $t(accountReadOnly ? 'labels.editUser' : 'labels.addUser') }}
              </h1>
            <button type="button" class="btn-close" data-bs-dismiss="modal" :aria-label="$t('close')"></button>
          </div>
          <div class="modal-body">
            <div class="mb-3">
              <label for="accountInput" class="form-label">{{ $t('ui.accountID') }}
              </label>
              <input
                  type="text"
                  class="form-control"
                  id="accountInput"
                  @blur="checkValid"
                  v-model="userForm.account"
                  :readonly="accountReadOnly == true ? 'readonly': false"
                  :disabled="accountReadOnly === true ? 'disabled': false"
                  :placeholder="$t('ui.accountIDShouldBeAnEmail')"
              />
              <div class="invalid-feedback">
                {{ $t('errors.emailRequired') }}
              </div>
            </div>
            <div class="mb-3" v-if="userForm.type !== 'google'">
              <label for="passwordInput" class="form-label">{{ $t('lockPassword') }}</label>
              <input
                  name="passwordInput"
                  type="password"
                  autocomplete="new-password"
                  class="form-control"
                  id="passwordInput"
                  v-model="userForm.password"
                  :placeholder="$t('ui.useAPasswordOf1272Bytes')"
                  @input="checkValid"
              />
              <div class="invalid-feedback">
                {{ $t('ui.passwordMustContainBetween12And72Bytes') }}
              </div>
            </div>
            <div class="mb-3">
              <label for="typeSelect" class="form-label">{{ $t('ui.type') }}</label>
              <select class="form-select" :aria-label="$t('ui.typeSelect')" id="typeSelect" name="typeSelect" v-model="userForm.type">
                <option value="" disabled>{{ $t('ui.openThisSelectMenu') }}</option>
                <option value="normal">{{ $t('ui.normal') }}</option>
                <option value="google">Google</option>
              </select>
            </div>
            <div class="mb-3" v-if="userForm.type === 'google'">
              <label for="googleIdInput" class="form-label">{{ $t('ui.googleAccountID') }}</label>
              <input class="form-control" id="googleIdInput" v-model="userForm.googleId" />
              <div class="form-text">{{ $t('ui.useTheImmutableGoogleAccountIDFromYourVerified') }}</div>
            </div>
            <div class="mb-3">
              <label for="roleSelect" class="form-label">{{ $t('role') }}</label>
              <select class="form-select" id="roleSelect" name="roleSelect" v-model="userForm.roleId" v-if="roles.length > 0">
                <option v-for="(item,key) in roles" :value="item._id" :key="key" :selected="userForm.roleId === item._id">{{item.name}}</option>
              </select>
              <div v-else>
                <i18n-t keypath="labels.addRoleHelp" tag="div" scope="global">
                  <template #link><router-link to="/admin/role" class="btn text-primary">{{ $t('ui.here') }}</router-link></template>
                </i18n-t>
              </div>

            </div>
            <div class="mb-3">
              <label class="form-label">
                {{ $t('ui.active') }}
                <div class="form-check">
                  <input class="form-check-input" type="radio" name="flexRadioDefault" id="flexRadioDefault1" value="1" v-model="userForm.active" :checked="userForm.active == 1">
                  <label class="form-check-label" for="flexRadioDefault1">
                    {{ $t('ui.yes') }}
                  </label>
                </div>
                <div class="form-check">
                  <input class="form-check-input" type="radio" name="flexRadioDefault" id="flexRadioDefault2" value="2" v-model="userForm.active" :checked="userForm.active == 2">
                  <label class="form-check-label" for="flexRadioDefault2">
                    {{ $t('ui.no') }}
                  </label>
                </div>
              </label>

            </div>
            <div class="mb-3">
              <label for="detailArea" class="form-label">{{ $t('ui.accountDetail') }}</label>
              <textarea class="form-control" id="detailArea" name="detailArea" rows="3" v-model="userForm.detail"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">{{$t('close')}}</button>
            <button type="button" class="btn btn-primary" @click="addUser" v-if="accountReadOnly == false">{{$t('add')}}</button>
            <button type="button" class="btn btn-primary" @click="editUser" v-else>{{$t('edit')}}</button>
            <div class="invalid-feedback">
            </div>
          </div>
        </div>
      </div>
    </div>
    <!--add user modal end-->

    <Action :label="deleteLabel" :id="showDeleteModal" :data-id="userId" :warning="$t('deleteRoleWarningHtml')" :info="$t('deleteRoleInfoHtml')" @action="deleteUser">
      <template #title="{title}">
        {{ $t('ui.areYouSureYouWantToDeleteTheUser') }}
      </template>
    </Action>
    <Btoast :id="id" ref="toastRef">
    </Btoast>
    <LoginModal :id="loginId" ref="loginModal"/>

  </div>
</template>
<script setup>
import { ref,reactive,computed,onMounted,toRefs,onUnmounted } from "vue";
import DeleteIcon from "../components/icons/delete_icon.vue";
import EditIcon from "../components/icons/edit_icon.vue";
import Pagination from "../components/pagination.vue";
import Action from "../components/action.vue";
import Btoast from "../components/btoast.vue";
import LoginModal from "../components/loginModal.vue";
import NoMessage from "../components/noMessage.vue";
import Spinner from "../components/spinner.vue";

const nav = computed(()=>{
  return Nav;
})

const [deleteLabel,delModal,showDeleteModal,account] = [ref("deleteLabel"),ref(null),ref("showDeleteModal"),ref("")];
const [id,toastRef] = [ref("userToast"),ref(null)];
const [users,accountReadOnly,addUserDetail] = [ref([]),ref(false),ref(null)];
const [page,pageSize,cursor,total] = [ref(1),ref(10),ref(0),ref(0)];
const [accountInput,userId] = [ref(""),ref("")];
const [loading] = [ref(false)];

const [loginId,loginModal] = [ref("staticBackdrop"),ref("loginModal")];


let datas = reactive({
  userForm:{
    account:"",
    password:"",
    type:"normal",
    active:1,
    roleId:"",
    detail:""
  }
});
const roles = ref([]);

async function roleList(){
  try {
    let res = await roleApi.List(1,100);

    if(res.data !== null){
      roles.value = res.data;
    }

  }catch (e) {
    console.log(e.status)
    toastRef.value.show(e);
  }

}

async function userList(){
  loading.value = true;
  try {
    let res = await userApi.List(page.value,pageSize.value,accountInput.value);
    users.value = res.data ?? [];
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
   userList();
  const ele = document.getElementById("addUserDetail");
  ele.addEventListener('hidden.bs.modal', () => {
    datas.userForm = {};
    accountReadOnly.value = false;
  });

})

onUnmounted(()=>{
  document.querySelectorAll(".modal-backdrop").forEach(el => el.remove());
})

function SearchByAccount(){
  userList();
}

function changePage(page,cursor){
  page.value = page;
  cursor.value = cursor;
  Storage.SetItem("page",page)

  userList();
}

function checkValid(e){

  let next = e.currentTarget.nextElementSibling;
  next.style.display = "none";
  //check account
  if(e.currentTarget.id === "accountInput"){
    if(datas.userForm.account === "" || Base.CheckEmail(datas.userForm.account) === false){
      next.style.display = "block";
    }
  }
  //check password
  if(e.currentTarget.id === 'passwordInput'){
    let len = datas.userForm.password.length;
    if(len <= 0){
      next.style.display = "none";
      return;
    }
    const bytes = new TextEncoder().encode(datas.userForm.password).length;
    if(bytes < 12 || bytes > 72){
      next.style.display = "block";
      next.style.color = "#dc3545";
    }
  }
}


function addUserModal(){
  const ele = document.getElementById("addUserDetail");
  addUserDetail.value = new bootstrap.Modal(ele);
  addUserDetail.value.show(ele);
  roleList();
}

async function addUser(e){

  try {
    await userApi.Add(datas.userForm);

    addUserDetail.value.hide();
    toastRef.value.show("success");
    setTimeout(async ()=>{
      await userList();
    },3000);

  }catch (e) {
    if(e.status === 401){
      loginModal.value.error(new Error(e));
      return
    }
    toastRef.value.show(e);
  }
  
}

async function editUser(){
  try {
    let res = await userApi.Edit(datas.userForm);
    addUserDetail.value.hide();
    toastRef.value.show("success");
    await userList();
  }catch (e) {
    if(e.status === 401){
      loginModal.value.error(new Error(e));
      return
    }
    toastRef.value.show(e);
  }
}

function deleteUserModal(item){
  account.value = "";
  userId.value = "";
  const ele = document.getElementById("showDeleteModal");
  delModal.value = new bootstrap.Modal(ele);
  delModal.value.show(ele);
  account.value  = item._id;
  userId.value = item._id;
}

async function deleteUser(){
  delModal.value.hide();

  try {
    let res = await userApi.Delete(account.value);
    console.log(res);
    toastRef.value.show("success");
    await userList();
  }catch (e) {
    if(e.status === 401){
      loginModal.value.error(new Error(e));
      return
    }
    toastRef.value.show(e);
  }

}

function editUserModal(item){
  datas.userForm = item;
  accountReadOnly.value = true;
  const ele = document.getElementById("addUserDetail");

  addUserDetail.value = new bootstrap.Modal(ele);
  addUserDetail.value.show(ele);

  roleList();
}

const {userForm} = toRefs(datas);
</script>

<style scoped>
.user {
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
  .user {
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

.account-cell {
  font-weight: 500;
}


.user-tools {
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

.account-search {
  max-width: 36rem;
  min-width: 0;
}

.account-search label {
  display: block;
  margin-bottom: 0.375rem;
  color: #64748b;
  font-size: 0.75rem;
  font-weight: 500;
}

.user-tools .form-control,
.user-editor .form-control,
.user-editor .form-select {
  min-height: 38px;
  border-color: #e2e8f0;
  border-radius: 6px;
  color: #475569;
  font-size: 0.875rem;
}

.user-tools .form-control::placeholder {
  color: #94a3b8;
}

.user-tools .form-control:focus,
.user-editor .form-control:focus,
.user-editor .form-select:focus {
  border-color: #93c5fd;
  box-shadow: 0 0 0 3px rgba(13, 110, 253, 0.08);
}

.user-tools .btn,
.user-editor .modal-footer .btn {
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

.user-status,
.user-type {
  display: inline-flex;
  align-items: center;
  padding: 0.25rem 0.5rem;
  border-radius: 5px;
  font-size: 0.75rem;
  font-weight: 500;
  white-space: nowrap;
}

.user-status.green {
  background: rgba(25, 135, 84, 0.08);
  color: #198754;
}

.user-status.red {
  background: rgba(220, 53, 69, 0.08);
  color: #dc3545;
}

.user-type {
  background: #f1f5f9;
  color: #475569;
}

.account-detail {
  max-width: 16rem;
  color: #64748b;
  vertical-align: middle;
}

.user-editor .modal-content {
  border: 1px solid #e2e8f0;
  border-radius: 0.875rem;
}

.user-editor .modal-header {
  padding: 1.125rem 1.5rem;
  border-bottom-color: #edf0f3;
  border-radius: calc(0.875rem - 1px) calc(0.875rem - 1px) 0 0;
  background: #f8f9fb;
}

.user-editor .modal-title {
  font-weight: 600;
}

.user-editor .modal-body {
  padding: 1.5rem;
}

.user-editor .form-label {
  color: #475569;
  font-size: 0.8125rem;
  font-weight: 500;
}

.user-editor .form-check {
  margin-top: 0.375rem;
}

.user-editor .modal-footer {
  padding: 1rem 1.5rem;
  border-top-color: #edf0f3;
  background: #f8f9fb;
  border-radius: 0 0 calc(0.875rem - 1px) calc(0.875rem - 1px);
}

.user-editor .modal-footer .btn-secondary {
  --bs-btn-bg: #fff;
  --bs-btn-color: #475569;
  --bs-btn-border-color: #e2e8f0;
  --bs-btn-hover-bg: #f1f5f9;
  --bs-btn-hover-color: #334155;
  --bs-btn-hover-border-color: #cbd5e1;
}

@media (max-width: 575.98px) {
  .user-tools {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    padding: 1rem;
  }

  .account-search {
    grid-column: 1 / -1;
    max-width: none;
  }

  .user-tools .btn {
    width: 100%;
  }

  .add-action {
    padding-left: 0;
    border-left: 0;
  }

  .user-editor .modal-body {
    padding: 1rem;
  }
}
</style>
