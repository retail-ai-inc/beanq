<template>
  <main class="idle-lock" role="dialog" aria-modal="true" aria-labelledby="lock-title">
    <form class="lock-card" @submit.prevent="unlock">
      <LanguageSelect />
      <h1 id="lock-title">{{ $t("screenLocked") }}</h1>
      <p>{{ $t("screenLockHint") }}</p>
      <label for="unlock-password">{{ $t("lockPassword") }}</label>
      <input ref="input" id="unlock-password" v-model="password" type="password"
        autocomplete="current-password" required :disabled="busy" />
      <p v-if="error" class="lock-error" role="alert">{{ $uiError(error) }}</p>
      <button class="btn btn-primary" type="submit" :disabled="busy || !password">{{ $t("unlockScreen") }}</button>
      <button class="btn btn-outline-secondary" type="button" :disabled="busy" @click="logout">{{ $t("logOut") }}</button>
      <p class="lock-help">{{ $t("screenLockLoginHint") }}</p>
    </form>
  </main>
</template>

<script setup>
import {ref,onMounted} from "vue";
import LanguageSelect from "../../static/components/languageSelect.vue";
const password = ref("");
const error = ref("");
const busy = ref(false);
const input = ref(null);
onMounted(() => input.value?.focus());
async function unlock() {
  if (busy.value || !password.value) return;
  busy.value = true;
  error.value = "";
  try {
    await userApi.Check(password.value);
    password.value = "";
    IdleLock.Reset();
  } catch (failure) {
    password.value = "";
    error.value = failure.response?.status === 403 ? "lockIncorrectPassword" : "lockVerificationFailed";
  } finally {
    busy.value = false;
  }
}
async function logout() {
  busy.value = true;
  try { await request.post("auth/logout"); } catch (_) {
    error.value = "errors.logoutFailed";
    busy.value = false;
    return;
  }
  Storage.Clear();
  IdleLock.Stop();
  window.location.replace(uiURL("#/login").href);
}
</script>

<style scoped>
.idle-lock { position: fixed; inset: 0; z-index: 10000; display: flex; align-items: center;
  justify-content: center; background: #f1f5f9; padding: 24px; overflow: auto; }
.lock-card { width: 100%; max-width: 420px; padding: 32px; border-radius: 16px;
  background: white; color: #334155; box-shadow: 0 12px 40px #0f172a18; }
h1 { font-size: 1.5rem; margin-bottom: 16px; }
label { display: block; margin-bottom: 8px; }
input { width: 100%; padding: 10px; border: 1px solid #94a3b8; border-radius: 6px; margin-bottom: 16px; }
button { margin-right: 8px; margin-bottom: 8px; }
.lock-error { color: #b91c1c; }
.lock-help { font-size: .875rem; margin-top: 16px; margin-bottom: 0; }
</style>
