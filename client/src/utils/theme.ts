let globalTheme = 'light'

export const setGlobalTheme = (dark: boolean) => {
  globalTheme = dark ? 'dark' : 'light'
}

export const getGlobalTheme = () => globalTheme
