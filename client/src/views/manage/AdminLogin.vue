<template>
  <div class="admin-login">
    <div class="admin-login__card">
      <span class="eyebrow">Trang quản trị</span>
      <h1 class="display-md admin-login__title">Đăng nhập trang quản trị</h1>
      <p class="admin-login__hint">Chỉ dành cho tài khoản quản trị viên. Tài khoản và mật khẩu ban đầu đều là admin, vui lòng đổi mật khẩu ngay sau khi đăng nhập.</p>

      <form class="admin-login__form" @submit.prevent="submit">
        <label class="field">
          <span class="field__label">Tài khoản</span>
          <input v-model.trim="form.userName" class="field__input" type="text" autocomplete="username"
                 placeholder="Tên người dùng hoặc email"/>
        </label>
        <label class="field">
          <span class="field__label">Mật khẩu</span>
          <input v-model="form.password" class="field__input" type="password"
                 autocomplete="current-password" placeholder="Mật khẩu đăng nhập"/>
        </label>

        <button class="btn btn-primary admin-login__submit" type="submit" :disabled="loading">
          {{ loading ? 'Đang đăng nhập…' : 'Vào trang quản trị' }}
        </button>
      </form>

      <RouterLink class="admin-login__back" to="/">← Về trang người dùng</RouterLink>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { toast } from '@/utils/toast'
import { ApiPost } from '@/utils/request'
import { getToken, setUser } from '@/utils/token'

const router = useRouter()
const route = useRoute()
const loading = ref(false)
const form = reactive({ userName: '', password: '' })

const redirectTarget = () => {
  const r = String(route.query.redirect || '')
  return r.startsWith('/admin/') && !r.startsWith('/admin/login') ? r : '/admin/index'
}

const submit = () => {
  if (!form.userName || !form.password) return toast.error('Tên người dùng và mật khẩu không được để trống')
  loading.value = true
  // /login 只接受管理员账户, 普通用户会返回「没有后台管理权限」
  ApiPost('/login', { userName: form.userName, password: form.password }).then((resp: any) => {
    if (resp?.code !== 0) {
      toast.error(resp?.msg || 'Đăng nhập thất bại')
      return
    }
    if (!getToken()) return toast.error('Không nhận được thông tin xác thực đăng nhập, vui lòng thử lại')
    setUser(resp.data)
    toast.success('Đăng nhập thành công')
    router.replace(redirectTarget())
  }).catch(() => undefined).finally(() => (loading.value = false))
}
</script>

<style scoped>
.admin-login {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: var(--shell-pad);
  background:
    radial-gradient(60% 50% at 50% 0%, rgb(var(--glow-rgb) / .16), transparent 70%),
    var(--bg);
}

.admin-login__card {
  width: min(420px, 100%);
  padding: 2.25rem;
  border-radius: var(--r-xl);
  background: var(--bg-elevated);
  border: 1px solid var(--line);
  box-shadow: var(--shadow-lg);
}

.admin-login__title {
  margin-top: .7rem;
}

.admin-login__hint {
  margin-top: .5rem;
  font-size: 13px;
  line-height: 1.6;
  color: var(--fg-subtle);
}

.admin-login__form {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  margin-top: 1.75rem;
}

.field {
  display: flex;
  flex-direction: column;
  gap: .4rem;
}

.field__label {
  font-size: 12.5px;
  color: var(--fg-muted);
}

.field__input {
  height: 44px;
  padding: 0 1rem;
  font-size: 14px;
  color: var(--fg);
  border-radius: var(--r-md);
  border: 1px solid var(--line-strong);
  background: var(--bg);
  outline: none;
  transition: border-color .2s var(--ease), box-shadow .2s var(--ease);
}

.field__input:focus {
  border-color: var(--accent);
  box-shadow: 0 0 0 3px rgb(var(--glow-rgb) / .18);
}

.admin-login__submit {
  width: 100%;
  margin-top: .5rem;
}

.admin-login__submit:disabled {
  opacity: .6;
  cursor: not-allowed;
}

.admin-login__back {
  display: inline-block;
  margin-top: 1.25rem;
  font-size: 13px;
  color: var(--fg-subtle);
}

.admin-login__back:hover {
  color: var(--accent);
}
</style>
