<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { columns, type UserColumn } from '~/components/admin/users/columns'

import DataTable from '~/components/admin/users/data-table.vue'
import Input from '~/components/ui/input/Input.vue'


import {
  Breadcrumb,
  BreadcrumbEllipsis,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from '@/components/ui/breadcrumb'

const data = ref<UserColumn[]>([])





onMounted(async () => {
  const userStore = useUserStore();

  await userStore.getAllUsers();

  data.value = userStore.users!;
})
</script>

<template>

  <AdminSidebar>

    <div class="flex flex-col p-4 pt-0">

      <div class="p-4 pb-2 pt-2">
        <Breadcrumb>
          <BreadcrumbList>
            <BreadcrumbItem>
              <BreadcrumbLink>
                <NuxtLink href="/admin">
                  Admin
                </NuxtLink>
              </BreadcrumbLink>
            </BreadcrumbItem>
            <BreadcrumbSeparator />
            <BreadcrumbItem>
              <BreadcrumbPage>
                Nutzer
              </BreadcrumbPage>
            </BreadcrumbItem>
          </BreadcrumbList>
        </Breadcrumb>

      </div>

      <DataTable :columns="columns" :data="data" />

    </div>

  </AdminSidebar>
</template>
