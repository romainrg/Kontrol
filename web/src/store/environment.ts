import { create } from 'zustand'
import { persist } from 'zustand/middleware'

interface EnvironmentState {
  currentEnvironmentId: string | null
  setCurrentEnvironmentId: (id: string) => void
}

export const useEnvironmentStore = create<EnvironmentState>()(
  persist(
    (set) => ({
      currentEnvironmentId: null,
      setCurrentEnvironmentId: (id: string) => set({ currentEnvironmentId: id }),
    }),
    {
      name: 'kontrol-environment',
    },
  ),
)
