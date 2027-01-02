<script setup lang="ts">


import {
   Breadcrumb,
   BreadcrumbEllipsis,
   BreadcrumbItem,
   BreadcrumbLink,
   BreadcrumbList,
   BreadcrumbPage,
   BreadcrumbSeparator,
} from '@/components/ui/breadcrumb'

import {
   Select,
   SelectContent,
   SelectItem,
   SelectTrigger,
   SelectValue,
} from '@/components/ui/select'


import {
   Field,
   FieldContent,
   FieldDescription,
   FieldGroup,
   FieldLabel,
   FieldSet,
   FieldTitle,
} from '@/components/ui/field'
import {
   RadioGroup,
   RadioGroupItem,
} from '@/components/ui/radio-group'





   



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
                     <BreadcrumbLink>
                        <NuxtLink href="/admin/users">
                           Nutzer
                        </NuxtLink>
                     </BreadcrumbLink>
                  </BreadcrumbItem>
                  <BreadcrumbSeparator />
                  <BreadcrumbItem>
                     <BreadcrumbPage>
                        Erstellen
                     </BreadcrumbPage>
                  </BreadcrumbItem>
               </BreadcrumbList>
            </Breadcrumb>

         </div>

         <form>
            <FieldGroup>


               <FieldSet>

                  <Field>
                     <FieldLabel for="username">
                        Nutzername
                     </FieldLabel>
                     <Input id="username" type="text" placeholder="Max Mustermann" size="lg" autocomplete="off" />
                     <FieldError>Darf nicht leer sein</FieldError>
                  </Field>

                  <Field>
                     <FieldLabel for="usercode">
                        Usercode
                     </FieldLabel>
                     <Input id="usercode" type="text" placeholder="123456789" size="lg" autocomplete="off" />
                     <FieldError  >Darf nicht leer sein</FieldError>
                  </Field>

               </FieldSet>



               <FieldSet>
                  <FieldLabel>
                     Rolle
                  </FieldLabel>

                  <RadioGroup default-value="user" class="flex flex-row">

                        <FieldLabel for="role-admin">
                           <Field orientation="horizontal">
                              <FieldContent>
                                 <FieldTitle>Admin</FieldTitle>
                              </FieldContent>
                              <RadioGroupItem id="role-admin" value="admin" />
                           </Field>
                        </FieldLabel>

                        <FieldLabel for="role-user">
                           <Field orientation="horizontal">
                              <FieldContent>
                                 <FieldTitle>Nutzer</FieldTitle>
                              </FieldContent>
                              <RadioGroupItem id="role-user" value="user" />
                           </Field>
                        </FieldLabel>

                  </RadioGroup>
               </FieldSet>

               <Field orientation="horizontal">

                  <Button variant="outline" type="button" size="lg" @click="navigateTo('/admin/users')">
                     Abbrechen
                  </Button>

                  <Button type="submit" size="lg">
                     Erstellen
                  </Button>
               </Field>


            </FieldGroup>

         </form>


      </div>
   </AdminSidebar>
</template>