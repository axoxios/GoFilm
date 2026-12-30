export interface UiColumn {
    key: string
    label: string
    width?: string
    minWidth?: string
    align?: 'left' | 'center' | 'right'
    sortable?: boolean
}

export interface UiOption {
    label: string
    value: any
    disabled?: boolean
    hint?: string
}
