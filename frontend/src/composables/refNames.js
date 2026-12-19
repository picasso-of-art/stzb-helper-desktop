import { ref } from 'vue'
import { api } from '../api'

// 武将 / 战法名字典。程序内置了一份，拉一次全局缓存。
const heroes = ref({})
const skills = ref({})
const loaded = ref(false)
let pending = null

export function useRefNames () {
  function ensure () {
    if (loaded.value) return Promise.resolve({ heroes: heroes.value, skills: skills.value })
    if (pending) return pending
    pending = api.GetReferenceNames().then((res) => {
      if (res && res.code === 200 && res.data) {
        // 后端返回的是 JSON 字符串
        let data = res.data
        if (typeof data === 'string') {
          try { data = JSON.parse(data) } catch { data = {} }
        }
        heroes.value = data.heroes || {}
        skills.value = data.skills || {}
      }
      loaded.value = true
      pending = null
      return { heroes: heroes.value, skills: skills.value }
    }).catch(() => {
      loaded.value = true
      pending = null
      return { heroes: {}, skills: {} }
    })
    return pending
  }

  function heroName (id) {
    if (!id) return ''
    const key = String(id)
    const direct = heroes.value[key]
    if (direct) return direct
    // SP 武将：130xxx = 基础武将 id + 30000
    if (/^13\d{4}$/.test(key)) {
      const base = heroes.value[String(Number(key) - 30000)]
      if (base) return base
    }
    return ''
  }

  function skillName (id) {
    if (!id) return ''
    return skills.value[String(id)] || ''
  }

  return { heroes, skills, ensure, heroName, skillName }
}
