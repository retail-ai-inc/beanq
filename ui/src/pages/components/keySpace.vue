<template>
  <div class="card">
    <div class="card-header bg-secondary text-white">
      {{ $t('ui.keySpace') }}
    </div>
    <table class="table table-striped table-hover" style="table-layout: fixed">
      <thead>
      <tr>
        <th scope="col" class="text-start pl-10">{{ $t('ui.dbName') }}</th>
        <th scope="col" class="text-end">{{ $t('redisKeys') }}</th>
        <th scope="col" class="text-end">{{ $t('ui.expires') }}</th>
        <th scope="col" class="text-end pr-10">{{ $t('ui.avgTtl') }}</th>
      </tr>
      </thead>
      <tbody>
      <tr v-for="(item,key) in keyspace" :key="key">
        <td class="text-start pl-10">{{item.dbname}}</td>
        <td class="text-end">{{item.keys}}</td>
        <td class="text-end">{{item.expires}}</td>
        <td class="text-end pr-10">{{item.avg_ttl}}</td>
      </tr>
      </tbody>
    </table>
  </div>
</template>
<script setup>
import {defineProps} from "vue";

const props = defineProps({
  keyspace:Array
})

</script>
<style>
.pl-10 {
  padding-left: 10px
}
.pr-10 {
  padding-right: 10px
}
.text-bold {
  font-weight: bold;
}
</style>