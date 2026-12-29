const fmt = {
    dateFormat(dateStamp: number, format: string = 'dd/mm/YYYY HH:MM:SS') {
        // Hiển thị theo giờ Việt Nam (Asia/Ho_Chi_Minh), dateStamp tính bằng mili giây
        const parts = new Intl.DateTimeFormat('vi-VN', {
            timeZone: 'Asia/Ho_Chi_Minh', hourCycle: 'h23',
            year: 'numeric', month: '2-digit', day: '2-digit',
            hour: '2-digit', minute: '2-digit', second: '2-digit'
        }).formatToParts(new Date(dateStamp))
        const part = (type: string) => parts.find((p) => p.type === type)?.value ?? ''
        const opt = {
            "Y+": part('year'),    // Năm
            "m+": part('month'),   // Tháng
            "d+": part('day'),     // Ngày
            "H+": part('hour'),    // Giờ
            "M+": part('minute'),  // Phút
            "S+": part('second')   // Giây
        };
        for (let k in opt) {
            // 正则匹配对应的 opt key
            let r = new RegExp("(" + k + ")").exec(format);
            // 如果有匹配成功项
            if (r) {
                format = format.replace(r[1], (r[1].length == 1) ? (opt[k as keyof typeof opt]) : (opt[k as keyof typeof opt].padStart(r[1].length, "0")))
            }
        }
        return format;
    },
    secondToTime(seconds: number) {
        const hours = Math.floor(seconds / 3600);
        const minutes = Math.floor((seconds % 3600) / 60);
        const remainingSeconds = Math.floor(seconds % 60);
        let timeStr = ''
        timeStr = hours < 10 ? `0${hours}` : `${hours}`;
        timeStr += minutes < 10 ? `:0${minutes}` : `:${minutes}`;
        timeStr += remainingSeconds < 10 ? `:0${remainingSeconds}` : `:${remainingSeconds}`;
        return timeStr;
    }
}

// 采集简介只作为文本展示，不向页面注入远端 HTML。
export const plainText = (value: unknown): string => {
    const document = new DOMParser().parseFromString(String(value ?? ''), 'text/html')
    document.querySelectorAll('script, style, iframe, object').forEach(node => node.remove())
    document.querySelectorAll('br').forEach(node => node.replaceWith('\n'))
    return (document.body.textContent || '').replace(/\s+/g, ' ').trim()
}

export {fmt}