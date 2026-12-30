import { reactive } from 'vue'

/*
  登录凭证与当前用户信息
  前台用户与后台管理员共用一个 token(后端单点登录, 一个账号只有一个有效 token),
  通过 user.role 区分是否能进入后台
*/

const TOKEN_KEY = 'auth'
const USER_KEY = 'auth-user'

export interface AuthUser {
    id: number
    userName: string
    nickName?: string
    email?: string
    avatar?: string
    role: 'admin' | 'member' | string
    createdAt?: string
}

const readJSON = <T>(key: string): T | null => {
    try {
        return JSON.parse(localStorage.getItem(key) as string) as T
    } catch {
        return null
    }
}

const authState = reactive<{ user: AuthUser | null }>({ user: readJSON<AuthUser>(USER_KEY) })

const setToken = (token: string) => {
    const auth = { key: 'auth-token', value: token }
    localStorage.setItem(TOKEN_KEY, JSON.stringify(auth))
}

const getToken = (): { key: string, value: string } | null => readJSON(TOKEN_KEY)

const setUser = (user: AuthUser | null) => {
    authState.user = user
    if (user) localStorage.setItem(USER_KEY, JSON.stringify(user))
    else localStorage.removeItem(USER_KEY)
}

const isAdmin = () => !!getToken() && authState.user?.role === 'admin'

const clearAuthToken = () => {
    localStorage.removeItem(TOKEN_KEY)
    setUser(null)
}

export { setToken, getToken, clearAuthToken, setUser, isAdmin, authState }
