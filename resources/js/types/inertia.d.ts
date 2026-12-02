export interface RoleSummary {
  id: number
  name: string
  slug: string
}

export interface UserResource {
  id: number
  name: string
  email: string
  avatar?: string
  is_active: boolean
  is_super_admin: boolean
  two_factor_enabled?: boolean
  last_login_at?: string | null
  created_at?: string
  roles?: RoleSummary[]
  role_ids?: number[]
}

export interface MenuTreeItem {
  id: number
  parent_id: number
  type: 'directory' | 'menu' | 'button'
  name: string
  code: string
  path?: string
  icon?: string
  sort?: number
  is_visible?: boolean
  children?: MenuTreeItem[]
}

export interface RoleResource {
  id: number
  name: string
  slug: string
  description: string
  is_system: boolean
  permission_ids: number[]
  created_at: string
}

export interface SettingResource {
  id: number
  group: string
  key: string
  label: string
  value: string
  type: 'string' | 'text' | 'bool' | 'image'
}

export interface AuditLogResource {
  id: number
  user_id: number
  user_name: string
  user_email: string
  method: string
  path: string
  ip: string
  status_code: number
  duration_ms: number
  payload: string
  created_at: string
}

export interface MediaResource {
  id: number
  user_id: number
  user_name: string
  disk: string
  url: string
  original_name: string
  mime_type: string
  is_image: boolean
  size: number
  created_at: string
}

export interface DictionaryItemResource {
  id: number
  dictionary_id: number
  label: string
  value: string
  badge_color: string
  sort: number
  is_active: boolean
}

export interface DictionaryResource {
  id: number
  name: string
  code: string
  description: string
  items: DictionaryItemResource[]
}

export interface AnnouncementResource {
  id: number
  title: string
  content: string
  level: 'info' | 'success' | 'warning'
  is_published: boolean
  published_at?: string | null
  author_name: string
  is_read: boolean
  created_at: string
}

export interface LoginLogResource {
  id: number
  user_id: number
  email: string
  ip: string
  user_agent: string
  success: boolean
  reason: string
  created_at: string
}

export interface ScheduledTaskResource {
  id: number
  name: string
  command: string
  cron_expr: string
  description: string
  is_active: boolean
  last_run_at?: string | null
  last_status: 'idle' | 'success' | 'failed'
  last_output: string
  last_duration_ms: number
}

export interface PageMeta {
  total: number
  page: number
  per_page: number
  last_page: number
}

export interface PageResult<T> {
  data: T[]
  meta: PageMeta
}

export interface SharedProps {
  app: {
    name: string
    env: string
  }
  auth: {
    user: UserResource | null
  }
  menus: MenuTreeItem[]
  permissions: string[]
  settings: Record<string, string>
  notifications?: {
    unreadCount: number
    items: AnnouncementResource[]
  }
  flash: {
    success?: string
    error?: string
    warning?: string
  }
  errors: Record<string, string | Record<string, string>>
  [key: string]: unknown
}
