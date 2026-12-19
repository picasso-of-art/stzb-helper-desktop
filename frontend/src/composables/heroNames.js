import { ref } from 'vue'
import { api } from '../api'

// 武将 id -> 中文名。只拉一次，全局缓存；表为空时返回空对象，调用方回退到 id。
const names = ref({})
const loaded = ref(false)
let pending = null

export function useHeroNames () {
  function ensure () {
    if (loaded.value) return Promise.resolve(names.value)
    if (pending) return pending
    pending = api.GetHeroNames().then((res) => {
      if (res && res.code === 200 && res.data) names.value = res.data
      loaded.value = true
      pending = null
      return names.value
    }).catch(() => {
      loaded.value = true
      pending = null
      return names.value
    })
    return pending
  }

  // heroName(id) returns 中文名, or the id as a string when unknown
  function heroName (id) {
    if (!id) return '—'
    const n = names.value[id]
    return n || String(id)
  }

  function hasName (id) {
    return !!(id && names.value[id])
  }

  return { names, ensure, heroName, hasName }
}
