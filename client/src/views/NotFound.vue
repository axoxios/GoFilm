<template>
  <div class="nf">
    <div class="shell nf__inner">
      <span class="eyebrow">404</span>
      <h1 class="display-xl nf__title">Trang đã bị lạc mất</h1>
      <p class="nf__text">Trang bạn truy cập không tồn tại hoặc đã bị gỡ bỏ.</p>
      <div class="nf__actions">
        <RouterLink class="btn btn-primary" to="/">Về trang chủ</RouterLink>
        <RouterLink class="btn btn-ghost" to="/search">Tìm kiếm phim</RouterLink>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
</script>

<style scoped>
.nf {
  display: flex;
  align-items: center;
  min-height: 70vh;
}

.nf__title {
  margin-top: .8rem;
  color: var(--fg);
}

.nf__text {
  margin-top: .75rem;
  font-size: 15px;
  color: var(--fg-muted);
}

.nf__actions {
  display: flex;
  gap: .75rem;
  margin-top: 1.75rem;
  flex-wrap: wrap;
}
</style>
