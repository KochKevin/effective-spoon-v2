<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { columns, type UserColumn } from '~/components/admin/users/columns'

import DataTable from '~/components/admin/users/data-table.vue'

const data = ref<UserColumn[]>([])





onMounted(async () => {
    const userStore = useUserStore();

    await userStore.getAllUsers();

    data.value = userStore.users!;
})
</script>

<template>

    <AdminSidebar>

  <div class="container py-10 mx-auto">
    <DataTable :columns="columns" :data="data" />
  </div>

  </AdminSidebar>
</template>
