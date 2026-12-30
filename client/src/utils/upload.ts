import { ApiPost } from './request'
import { toast } from './toast'

const uploadImage = async (file: File): Promise<string | null> => {
    if (!file.type.startsWith('image/')) {
        toast.error('Chỉ có thể tải lên tệp hình ảnh')
        return null
    }
    const formData = new FormData()
    formData.append('file', file)
    try {
        const resp: any = await ApiPost('/manage/file/upload', formData)
        if (resp?.code === 0) {
            toast.success(resp.msg || 'Tải lên thành công')
            return String(resp.data || '')
        }
        toast.error(resp?.msg || 'Tải lên thất bại')
    } catch {
    }
    return null
}

export { uploadImage }
