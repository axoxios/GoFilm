<template>
  <div class="pane">
    <section class="card">
      <header class="card__head">
        <h2 class="card__title">Đổi mật khẩu</h2>
        <p class="card__desc">Sau khi đổi, trạng thái đăng nhập trên các thiết bị khác vẫn còn hiệu lực, lần đăng nhập sau vui lòng dùng mật khẩu mới.</p>
      </header>

      <form class="form" @submit.prevent="submit">
        <label class="field">
          <span class="field__label">Mật khẩu hiện tại</span>
          <input v-model="form.password" class="field__input" type="password" autocomplete="current-password"
                 placeholder="Nhập mật khẩu hiện tại"/>
        </label>
        <label class="field">
          <span class="field__label">Mật khẩu mới</span>
          <input v-model="form.newPassword" class="field__input" type="password" autocomplete="new-password"
                 placeholder="Nhập mật khẩu mới"/>
          <span class="field__hint">8–12 ký tự, phải gồm chữ hoa, chữ thường, số và ký tự đặc biệt</span>
        </label>
        <label class="field">
          <span class="field__label">Xác nhận mật khẩu mới</span>
          <input v-model="form.confirm" class="field__input" type="password" autocomplete="new-password"
                 placeholder="Nhập lại mật khẩu mới"/>
        </label>
        <button class="btn btn-primary btn-sm field__submit" type="submit" :disabled="saving">
          {{ saving ? 'Đang gửi…' : 'Đổi mật khẩu' }}
        </button>
      </form>
    </section>

    <section class="card">
      <header class="card__head">
        <h2 class="card__title">Tài khoản đăng nhập</h2>
      </header>
      <div class="login-account">
        <div>
          <b>{{ account.userName || '—' }}</b>
          <p>{{ account.email || 'Chưa liên kết email' }}</p>
        </div>
        <RouterLink class="btn btn-ghost btn-sm" to="/me">Sửa hồ sơ</RouterLink>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { authState, setUser } from '@/utils/token'

const form = reactive({ password: '', newPassword: '', confirm: '' })
const account = reactive<Record<string, any>>({})
const saving = ref(false)

const submit = () => {
  if (saving.value) return
  if (!form.password || !form.newPassword) {
    toast.error('Vui lòng điền mật khẩu hiện tại và mật khẩu mới')
    return
  }
  if (form.newPassword !== form.confirm) {
    toast.error('Mật khẩu mới nhập hai lần không khớp')
    return
  }
  saving.value = true
  ApiPost('/changePassword', { password: form.password, newPassword: form.newPassword }).then((resp: any) => {
    if (resp?.code !== 0) {
      toast.error(resp?.msg || 'Đổi mật khẩu thất bại, vui lòng thử lại')
      return
    }
    toast.success('Đã đổi mật khẩu')
    form.password = ''
    form.newPassword = ''
    form.confirm = ''
  }).catch(() => undefined).finally(() => (saving.value = false))
}

onMounted(() => {
  Object.assign(account, authState.user || {})
  ApiGet('/user/info').then((resp: any) => {
    if (resp?.code !== 0) return
    Object.assign(account, resp.data)
    setUser(resp.data)
  }).catch(() => undefined)
})
</script>

<style scoped>
.pane {
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
}

.card {
  padding: 1.35rem clamp(1.1rem, 2vw, 1.6rem);
  border: 1px solid var(--line);
  border-radius: var(--r-lg);
  background: var(--bg-elevated);
}

.card__head {
  padding-bottom: .85rem;
  border-bottom: 1px solid var(--line);
}

.card__title {
  font-family: var(--font-display);
  font-size: 17px;
  font-weight: 600;
}

.card__desc {
  margin-top: .25rem;
  font-size: 12.5px;
  color: var(--fg-subtle);
}

.form {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  max-width: 460px;
  padding-top: 1.15rem;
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

.field__hint {
  font-size: 12px;
  color: var(--fg-faint);
}

.field__input {
  width: 100%;
  height: 42px;
  padding: 0 .9rem;
  font-size: 14px;
  color: var(--fg);
  border-radius: var(--r-md);
  border: 1px solid var(--line-strong);
  background: var(--surface);
  outline: none;
  transition: border-color .2s var(--ease), box-shadow .2s var(--ease), background-color .2s var(--ease);
}

.field__input::placeholder {
  color: var(--fg-faint);
}

.field__input:focus {
  border-color: rgb(var(--glow-rgb) / .7);
  background: var(--bg-elevated);
  box-shadow: 0 0 0 3px rgb(var(--glow-rgb) / .18);
}

.field__submit {
  align-self: flex-start;
  margin-top: .2rem;
}

.field__submit:disabled {
  opacity: .6;
  cursor: not-allowed;
}

.login-account {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding-top: 1.15rem;
}

.login-account b {
  font-size: 14px;
  font-weight: 600;
}

.login-account p {
  margin-top: .15rem;
  font-size: 12.5px;
  color: var(--fg-subtle);
}
</style>
