
import { createColumnHelper } from '@tanstack/vue-table'
import type { DataTableFeatures } from './features'
import type { UserRole } from '~/api'

// This type defines the shape of our data.
// You can use a Zod schema here if you want.
export interface UserColumn {
  name: string
  balance: number
  role: UserRole
}

// Use `accessor` for data columns and `display` for columns without one.
const columnHelper = createColumnHelper<DataTableFeatures, UserColumn>()

export const columns = columnHelper.columns([
  columnHelper.accessor('name', {
    header: 'Name',
  }),
  columnHelper.accessor('balance', {
    header: 'Kontostand',
  }),
  columnHelper.accessor('role', {
    header: 'Rolle',
  }),
])
