<template>
  <div class="database container-fluid">
    <header class="database-page-header">
      <div>
        <h5>{{ $t('database') }}</h5>
        <p>{{ $t('ui.inspectCollectionDocumentsStorageUsageAndIndexDetails') }}</p>
      </div>
      <span class="page-context">{{ $t('ui.infrastructureMongoDB') }}</span>
    </header>
    <section class="database-panel" :aria-label="$t('ui.databaseCollections')">
      <div class="panel-heading">
        <h6>{{ $t('ui.collections') }}</h6>
        <span>{{ $t('ui.valueLoaded', { value0: list.length }) }}</span>
      </div>
      <div class="table-responsive">
    <table class="table table-hover align-middle mb-0 collection-table">
      <thead>
      <tr>
        <th scope="col">#</th>
        <th scope="col">{{ $t('ui.collectionName') }}</th>
        <th scope="col" class="numeric-column">{{ $t('ui.documents') }}</th>
        <th scope="col" class="numeric-column">{{ $t('ui.storageSize') }}</th>
        <th scope="col" class="numeric-column">{{ $t('ui.indexes') }}</th>
        <th scope="col" class="numeric-column">{{ $t('ui.indexSize') }}</th>
        <th scope="col" class="text-center">{{ $t('ui.shard') }}</th>
      </tr>
      </thead>
      <tbody>
        <template v-for="(item, key) in list" :key="item.name">
          <tr class="py-5 align-middle">
            <th scope="row">{{ key + 1 }}</th>
            <td>{{ item.name }}</td>
            <td>{{ item.count }}</td>
            <td>{{ formatBytes(item.storageSize, 2) }}</td>
            <td>{{ item.indexes }}</td>
            <td>{{ formatBytes(item.totalIndexSize, 2) }}</td>
            <td>
              <svg v-if="item.sharded" xmlns="http://www.w3.org/2000/svg" width="18" height="18" fill="green" class="bi bi-check" viewBox="0 0 16 16">
                <path d="M10.97 4.97a.75.75 0 0 1 1.07 1.05l-3.99 4.99a.75.75 0 0 1-1.08.02L4.324 8.384a.75.75 0 1 1 1.06-1.06l2.094 2.093 3.473-4.425z"/>
              </svg>
              <svg v-else xmlns="http://www.w3.org/2000/svg" width="18" height="18" fill="red" class="bi bi-x" viewBox="0 0 16 16">
                <path d="M4.646 4.646a.5.5 0 0 1 .708 0L8 7.293l2.646-2.647a.5.5 0 0 1 .708.708L8.707 8l2.647 2.646a.5.5 0 0 1-.708.708L8 8.707l-2.646 2.647a.5.5 0 0 1-.708-.708L7.293 8 4.646 5.354a.5.5 0 0 1 0-.708"/>
              </svg>
            </td>
          </tr>
          <tr class="index-detail-row">
            <td colspan="7">
              <div class="index-detail-panel">
                <div class="index-detail-title">{{ $t('ui.indexDetails') }}</div>
                <table class="table index-table">
                  <thead class="table-light">
                    <tr>
                      <td style="font-weight: bold">{{ $t('ui.key') }}</td>
                      <td style="font-weight: bold">{{ $t('ui.size') }}</td>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="index in item.indexSizes" :key="index.Key">
                      <td>{{ index.Key }}</td>
                      <td>{{ formatBytes(index.Value, 2) }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </td>
          </tr>
        </template>
      </tbody>
    </table>
      </div>
    </section>
    <Btoast :id="toastId" ref="toastRef"></Btoast>
    <LoginModal :id="noticeId" ref="loginModal"/>
  </div>
</template>
<script setup>

import { ref,onMounted } from "vue";
import Btoast from "../components/btoast.vue";
import LoginModal from "../components/loginModal.vue";

const [toastId,toastRef] = [ref("toast-" + Math.random().toString(36)),ref("toastRef")]
const [noticeId,loginModal] = [ref("configBackdrop"),ref("loginModal")];

const list = ref([]);
const formatBytes = ByteConvert;

const getDetails = async () => {
  try{
    let res = await mongoApi.List();
    list.value = res;
    //toastRef.value.show("success");
  }catch (err) {
    if (err?.response?.status === 401){
      loginModal.value.error(err);
      return;
    }
    toastRef.value.show(err);
  }
}

onMounted(getDetails);
</script>

<style scoped>
.database {
  padding: 0;
}

.database-page-header,
.panel-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
}

.database-page-header {
  margin-bottom: 1.5rem;
}

.database-page-header h5 {
  margin: 0 0 0.375rem;
  font-size: 1.25rem;
  font-weight: 600;
}

.database-page-header p {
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

.database-panel {
  border: 1px solid #e2e8f0;
  border-radius: 0.75rem;
  background: #fff;
  box-shadow:
    0 -1px 4px rgba(0, 0, 0, 0.025),
    0 2px 4px rgba(0, 0, 0, 0.03),
    0 0 2px rgba(0, 0, 0, 0.018);
}

.panel-heading {
  flex-wrap: wrap;
  padding: 1rem 1.25rem;
}

.panel-heading h6 {
  margin: 0;
  font-size: 1rem;
  font-weight: 600;
}

.panel-heading > span {
  color: #6c757d;
  font-size: 0.75rem;
}

.table-responsive {
  border-radius: 0 0 calc(0.75rem - 1px) calc(0.75rem - 1px);
}

.database-panel :deep(.table) {
  --bs-table-border-color: #edf0f3;
  --bs-table-hover-bg: rgba(13, 110, 253, 0.035);
  margin: 0;
  font-size: 0.875rem;
}

.database-panel :deep(.table thead) {
  --bs-table-bg: #f8f9fb;
  --bs-table-color: #64748b;
}

.database-panel :deep(.table thead > tr > *) {
  padding: 0.625rem 1rem;
  border-top: 1px solid #edf0f3;
  font-size: 0.75rem;
  font-weight: 600 !important;
  white-space: nowrap;
}

.database-panel :deep(.collection-table > tbody > tr > *) {
  padding: 0.875rem 1rem;
  vertical-align: middle;
  font-variant-numeric: tabular-nums;
}

.database-panel :deep(.collection-table > tbody > tr > th) {
  color: #64748b;
  font-weight: 400;
}

.database-panel :deep(.collection-table > tbody > tr:not(.index-detail-row) > td:first-of-type) {
  color: #334155;
  font-weight: 600;
  overflow-wrap: anywhere;
}

.numeric-column,
.database-panel :deep(.collection-table > tbody > tr:not(.index-detail-row) > :nth-child(n + 3):nth-child(-n + 6)) {
  text-align: right;
}

.database-panel :deep(.collection-table > tbody > tr:not(.index-detail-row) > :last-child) {
  text-align: center;
}

.database-panel :deep(.collection-table > tbody > tr:not(.index-detail-row) > :first-child) {
  padding-left: 1.25rem;
}

.database-panel :deep(.collection-table > tbody > tr:not(.index-detail-row) > :last-child) {
  padding-right: 1.25rem;
}

.database-panel :deep(.index-detail-row > td) {
  padding: 0 1.25rem 1.25rem;
  --bs-table-hover-bg: transparent;
}

.database-panel :deep(.index-detail-row:last-child > td) {
  border-bottom-width: 0;
}

.database-panel :deep(.index-detail-panel) {
  border: 1px solid #e9ecef;
  border-radius: 8px;
  background: #f8f9fb;
  overflow: hidden;
}

.database-panel :deep(.index-detail-title) {
  padding: 0.625rem 0.875rem;
  color: #64748b;
  font-size: 0.75rem;
  font-weight: 500;
}

.database-panel :deep(.index-table) {
  --bs-table-bg: transparent;
  --bs-table-color: #475569;
  font-size: 0.8125rem;
}

.database-panel :deep(.index-table thead > tr > *) {
  padding: 0.5rem 0.875rem;
}

.database-panel :deep(.index-table tbody td) {
  padding: 0.625rem 0.875rem;
  overflow-wrap: anywhere;
}

.database-panel :deep(.index-table tr > :last-child) {
  width: 25%;
  text-align: right;
  font-variant-numeric: tabular-nums;
}

.database-panel :deep(.index-table tbody tr:last-child > *) {
  border-bottom-width: 0;
}

.database-panel :deep(.bi-check) {
  fill: #198754;
}

.database-panel :deep(.bi-x) {
  fill: #b4545e;
}

@media (max-width: 575.98px) {
  .database-page-header {
    align-items: flex-start;
    flex-direction: column;
  }

  .panel-heading {
    padding: 1rem;
  }

  .database-panel :deep(.index-detail-row > td) {
    padding: 0 0.75rem 0.875rem;
  }
}
</style>
