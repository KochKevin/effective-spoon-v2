<script setup lang="ts">

import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
} from "@/components/ui/sidebar"
import { ArrowBigLeft, ArrowLeft, ArrowRight, Code, Cog, Home, Icon, Package, User, User2, UserClock, UserRound, Users } from "@lucide/vue";


  
  const nav = [
    {
      title: "Startseite",
      url: "/admin",
      icon: Home
    },
    {
      title: "Nutzer",
      url: "/admin/users",
      icon: Users
    },
    {
      title: "Produkte",
      url: "/admin/products",
      icon: Package
    },
  
  ]
</script>

<template>
  <SidebarProvider>
    <Sidebar>
      <SidebarHeader class="flex flex-row items-center gap-4">
        <Cog/>
        <span class="font-bold">Admin Dashboard</span>
      </SidebarHeader>

      <SidebarContent>
        <SidebarGroup>
            <SidebarGroupContent>

                <SidebarMenuItem v-for="item in nav" :key="item.title">
                    <SidebarMenuButton size="lg">
                        <NuxtLink :to="item.url" class="flex items-center gap-4">
                            <component :is="item.icon" />
                            
                            <span>{{ item.title }}</span>
                        </NuxtLink>
                </SidebarMenuButton>

                

              </SidebarMenuItem>
            </SidebarGroupContent>
        </SidebarGroup>
        </SidebarContent>

      <SidebarFooter>


       <Button>
            <NuxtLink to="/dashboard" class="flex items-center gap-4">
                <ArrowLeft/>
                <span>Zurück zur Kasse</span>
            </NuxtLink>
        </Button>
      </SidebarFooter>


    </Sidebar>

    <SidebarInset class="rounded">
        <slot/>
       </SidebarInset>

  </SidebarProvider>
</template>
