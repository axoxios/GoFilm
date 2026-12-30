import assert from 'node:assert/strict'
import test from 'node:test'
import { buildPlayerUrl, juliangPlayerUrl, JULIANG_PLAYER_ORIGINS, isJuliangShare, withoutEpisodeNavigation, juliangProgress, matchingProgress, resolvePlaybackMode } from './juliangPlayer.ts'

test('Địa chỉ thông minh và tham số chữ ký được mã hoá đúng một lần', () => {
  const source = 'https://media.example/public/playback/token/smart.m3u8?sign=a%2Fb&key=x+y$z'
  const result = new URL(juliangPlayerUrl(source, 'jlm3u8'))
  assert.equal(result.origin, JULIANG_PLAYER_ORIGINS[0])
  assert.equal(result.pathname, '/parse')
  assert.equal(result.searchParams.get('url'), source)
  assert.equal(result.searchParams.get('autoplay'), '1')
  assert.equal(result.searchParams.size, 2)
})

test('Trang đầy đủ jlplayer không phân tích lại hay thay tên miền nguồn phim', () => {
  const source = 'https://player.example/s/token?key=abc%2Bdef'
  assert.equal(juliangPlayerUrl(source, 'jlplayer', 2), source)
})

test('Cổng dự phòng chỉ thay cổng phân tích, nguồn phim cũ cũng dùng trình phát Juliang', () => {
  const source = 'https://media.example/video.mp4?token=abc'
  const result = new URL(juliangPlayerUrl(source, '', 1))
  assert.equal(result.origin, JULIANG_PLAYER_ORIGINS[1])
  assert.equal(result.searchParams.get('url'), source)
  assert.equal(new URL(juliangPlayerUrl(source, '', 99)).origin, JULIANG_PLAYER_ORIGINS[0])
})

test('Từ chối địa chỉ trống, địa chỉ không hợp lệ và giao thức không phải HTTP', () => {
  for (const source of ['', 'not-a-url', 'javascript:alert(1)', 'data:text/html,test']) {
    assert.equal(juliangPlayerUrl(source, 'jlplayer'), '')
    assert.equal(juliangPlayerUrl(source, 'jlm3u8'), '')
  }
})

test('Địa chỉ trình phát cấu hình ở trang quản trị hỗ trợ mẫu {url} và chỉ điền tên miền', () => {
  const source = 'https://media.example/video.mp4?token=abc%2Bdef'
  assert.equal(buildPlayerUrl(source, 'jlm3u8', 'https://my.example/play?u={url}&autoplay=1'),
      `https://my.example/play?u=${encodeURIComponent(source)}&autoplay=1`)
  const byOrigin = new URL(buildPlayerUrl(source, 'jlm3u8', 'https://my.example/'))
  assert.equal(byOrigin.origin, 'https://my.example')
  assert.equal(byOrigin.pathname, '/parse')
  assert.equal(byOrigin.searchParams.get('url'), source)
  assert.equal(new URL(buildPlayerUrl(source, 'jlm3u8', 'javascript:alert(1)')).origin, JULIANG_PLAYER_ORIGINS[0])
  assert.equal(buildPlayerUrl(source, 'jlplayer', 'https://my.example/play?u={url}'), source)
})

test('Giữ nguyên địa chỉ jlplayer gốc có chữ ký, tên miền không rõ và định dạng không chuẩn', () => {
  const path = '/s/' + 'a'.repeat(32)
  for (const source of [
    'https://jimaoys95.com' + path + '?sign=a%2Bb',
    'https://jimaoys95.com.example.org' + path,
    'https://jimaoys95.com/s/token',
    'https://jimaoys95.com/parse?url=abc',
  ]) assert.equal(buildPlayerUrl(source, 'jlplayer'), source)
})

test('Chỉ xử lý trang phát đầy đủ Juliang, không thay đổi URL gốc hay phân tích m3u8 thông minh', () => {
  const url = 'https://jimaoys95.com/s/' + 'a'.repeat(32) + '?channel=abc'
  assert.equal(buildPlayerUrl(url, 'jlplayer'), url)
  assert.equal(isJuliangShare(url, 'jlplayer'), true)
  assert.equal(isJuliangShare(url, 'jlm3u8'), false)
  assert.equal(isJuliangShare(url.replace('.com', '.com.example.org'), 'jlplayer'), false)
  assert.equal(isJuliangShare(url.replace('/s/', '/parse/'), 'jlplayer'), false)
})

test('Chỉ giữ tập hiện tại, giữ thông tin mùa/tập cần cho khớp bình luận chạy và toàn bộ luồng phát', () => {
  const shareKey = 'a'.repeat(32)
  const page = 'https://jimaoys95.com/s/' + shareKey
  const boot = {
    shareKey, unit: 'ep2', title: '</script>',
    navigation: [{ unitId: 'ep1' }, { unitId: 'ep2', unitKind: 'EPISODE', seasonNumber: 2, episodeNumber: 7, summary: '本集简介' }, { unitId: 'ep3' }],
    sources: Array.from({ length: 8 }, (_, i) => ({ id: i, url: 'https://media.example/' + i + '?key=x%2By' })),
    danmaku: { apiBase: '/danmaku', year: 2026 }
  }
  const result = withoutEpisodeNavigation(JSON.stringify(boot), page)
  assert.deepEqual(JSON.parse(result), { ...boot, navigation: [boot.navigation[1]] })
  const unmatched = withoutEpisodeNavigation(JSON.stringify({ ...boot, unit: 'unknown' }), page)
  assert.deepEqual(JSON.parse(unmatched).navigation, [])
  assert.ok(!result.includes('</script>'))
  assert.throws(() => withoutEpisodeNavigation(JSON.stringify(boot), page.replace(shareKey, 'b'.repeat(32))))
  assert.throws(() => withoutEpisodeNavigation('{}', page))
})

test('Xem tiếp chỉ chấp nhận thời gian hợp lệ của hộp cát hiện tại, lưu tiến trình cuối trước khi chuyển tập, tách biệt tài khoản và khách', t => {
  const original = Object.getOwnPropertyDescriptor(globalThis, 'localStorage')
  const items = new Map()
  Object.defineProperty(globalThis, 'localStorage', { configurable: true, value: {
    getItem: key => items.get(key) ?? null,
    setItem: (key, value) => items.set(key, value)
  } })
  t.after(() => {
    if (original) Object.defineProperty(globalThis, 'localStorage', original)
    else delete globalThis.localStorage
  })
  const source = 'https://jimaoys95.com/s/' + 'a'.repeat(32)
  const frame = {}
  const progress = juliangProgress(source, 1)
  const message = seconds => ({ source: frame, origin: 'null', data: { type: 'gofilm:jl-progress', seconds } })
  const update = message(120)
  update.data.duration = 2080
  assert.deepEqual(progress.receive(update, frame), { progress: 120, duration: 2080 })
  progress.receive(message(121.5), frame)
  progress.receive(message(300), {})
  progress.receive({ ...message(300), origin: 'https://example.org' }, frame)
  for (const invalid of [-1, Infinity, NaN, '300', null]) progress.receive(message(invalid), frame)
  progress.flush()
  assert.equal(juliangProgress(source, 1).initial, 121.5)
  assert.equal(juliangProgress(source, 2).initial, 0)
  assert.equal(juliangProgress(source).initial, 0)
  assert.equal(juliangProgress('https://jimaoys95.com/s/' + 'b'.repeat(32), 1).initial, 0)
  progress.receive(message(0), frame)
  progress.flush()
  assert.equal(juliangProgress(source, 1).initial, 0)
})

test('Cổng lịch sử hỗ trợ tập 0, chỉ khôi phục tiến trình theo giây của cùng phim, luồng phát và tập', () => {
  const mid = '643949837544522068'
  const sourceId = '8A6D2FDE0C7241EB'
  const time = { progress: 143.5, duration: 2079.52 }
  const entry = { mid, sourceId, episodeIndex: 0, ...time }
  assert.deepEqual(matchingProgress(entry, mid, sourceId, 0), time)
  assert.equal(matchingProgress(entry, '643949837544522069', sourceId, 0), null)
  assert.equal(matchingProgress(entry, mid, 'other', 0), null)
  assert.equal(matchingProgress(entry, mid, sourceId, 1), null)
  assert.equal(matchingProgress(null, mid, sourceId, 0), null)
  assert.equal(matchingProgress({ ...entry, progress: -1 }, mid, sourceId, 0), null)
})

test('Chỉ jlplayer xuất trực tiếp, nguồn khác dù dùng địa chỉ trang chia sẻ cũng đi qua cổng phân tích đã cấu hình', () => {
  const source = 'https://jimaoys95.com/s/' + 'a'.repeat(32) + '?sign=a%2Bb&key=x+y'
  const prefix = 'https://custom.example/parse?url='
  assert.equal(buildPlayerUrl(source, 'jlplayer', prefix), source)
  for (const from of ['jlm3u8', 'm3u8', 'mp4', 'other', '']) {
    const result = new URL(buildPlayerUrl(source, from))
    assert.equal(result.origin + result.pathname, 'https://jimaoys99.com/parse')
    assert.equal(result.searchParams.get('url'), source)
    assert.equal(isJuliangShare(source, from), false)
    assert.equal(buildPlayerUrl(source, from, prefix), prefix + encodeURIComponent(source))
  }
})

test('Trang đầy đủ phân giải đường dẫn gốc của mô-đun OCR tới trang phát, giữ nguyên các cấu hình API khác', () => {
  const shareKey = 'a'.repeat(32)
  const page = 'https://jimaoys95.com/s/' + shareKey
  const boot = { shareKey, navigation: [], sources: [{}], assetBase: '/jl-shield-runtime', apiBase: '/jl-shield-runtime' }
  const result = JSON.parse(withoutEpisodeNavigation(JSON.stringify(boot), page))
  assert.deepEqual(result, { ...boot, assetBase: 'https://jimaoys95.com/jl-shield-runtime' })
  boot.assetBase = 'https://cdn.example/runtime'
  assert.deepEqual(JSON.parse(withoutEpisodeNavigation(JSON.stringify(boot), page)), boot)
})

test('resolvePlaybackMode định tuyến chính xác giữa JuliangShare, Video.js 10 và iframe', () => {
  const shareUrl = 'https://jimaoys95.com/s/' + 'a'.repeat(32)
  assert.deepEqual(resolvePlaybackMode(shareUrl, 'jlplayer'), { mode: 'juliang', src: shareUrl })

  const m3u8Url = 'https://cdn.example.com/movie/index.m3u8?token=abc'
  assert.deepEqual(resolvePlaybackMode(m3u8Url, 'jlm3u8'), { mode: 'videojs-hls', src: m3u8Url })
  assert.deepEqual(resolvePlaybackMode(m3u8Url, 'custom'), { mode: 'videojs-hls', src: m3u8Url })

  const tokenHls = 'https://cdn.example.com/playlist?token=xyz'
  assert.deepEqual(resolvePlaybackMode(tokenHls, 'jlm3u8'), { mode: 'videojs-hls', src: tokenHls })
  assert.deepEqual(resolvePlaybackMode(tokenHls, 'gfm3u8'), { mode: 'videojs-hls', src: tokenHls })

  const mp4Url = 'https://cdn.example.com/movie/episode1.mp4?expires=123'
  assert.deepEqual(resolvePlaybackMode(mp4Url, 'mp4'), { mode: 'videojs-native', src: mp4Url })
  assert.deepEqual(resolvePlaybackMode('https://cdn.example.com/v.webm', ''), { mode: 'videojs-native', src: 'https://cdn.example.com/v.webm' })

  const customParser = 'https://parser.example/play?u={url}'
  assert.deepEqual(resolvePlaybackMode(m3u8Url, 'jlm3u8', customParser), {
    mode: 'iframe',
    src: 'https://parser.example/play?u=' + encodeURIComponent(m3u8Url),
  })
  assert.deepEqual(resolvePlaybackMode(m3u8Url, 'jlm3u8', 'javascript:alert(1)'), {
    mode: 'videojs-hls',
    src: m3u8Url,
  })

  const unknownPage = 'https://other.example/watch/123'
  assert.equal(resolvePlaybackMode(unknownPage, 'other').mode, 'iframe')
  assert.deepEqual(resolvePlaybackMode('', 'jlm3u8'), { mode: 'iframe', src: '' })
  assert.deepEqual(resolvePlaybackMode('javascript:alert(1)', 'jlm3u8'), { mode: 'iframe', src: '' })
})
