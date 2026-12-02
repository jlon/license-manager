import { describe, expect, it } from 'vitest'
import { isStartLocked, resolveValidityWindow, validityDays } from '../validityWindow'

/**
 * 续期窗口回归。
 *
 * 线上事故：授权码续期一年，门户显示 273 天，设备仍显示 30 天试用到期日。
 * 原因是续期弹窗用的 daterange 禁用了今天以前的日期，已生效的授权码起始日
 * 只能被一起选到未来，得到 start == end == 未来某一天 的窗口；客户端校验
 * start_date > now 直接判为「尚未生效」并拒绝整份授权。
 */
const TODAY = new Date('2026-12-02T10:00:00')

describe('resolveValidityWindow', () => {
  it('已生效的授权码续期时保留原起始日', () => {
    const window = resolveValidityWindow({
      existingStart: '2026-12-01',
      startDate: '2027-08-31',
      endDate: '2027-08-31',
      permanent: false,
      today: TODAY
    })

    expect(window).toEqual({ ok: true, start: '2026-12-01', end: '2027-08-31' })
  })

  it('未生效的授权码可以指定未来起始日', () => {
    const window = resolveValidityWindow({
      existingStart: '2027-01-01',
      startDate: '2027-02-01',
      endDate: '2027-12-31',
      permanent: false,
      today: TODAY
    })

    expect(window).toEqual({ ok: true, start: '2027-02-01', end: '2027-12-31' })
  })

  it('到期日不晚于起始日时拒绝提交', () => {
    const window = resolveValidityWindow({
      existingStart: '2026-12-01',
      startDate: '2026-12-01',
      endDate: '2026-12-01',
      permanent: false,
      today: TODAY
    })

    expect(window).toEqual({ ok: false, reason: 'end-before-start' })
  })

  it('缺少日期时提示未选择', () => {
    const window = resolveValidityWindow({
      existingStart: '2026-12-01',
      startDate: '2026-12-01',
      endDate: '',
      permanent: false,
      today: TODAY
    })

    expect(window).toEqual({ ok: false, reason: 'missing' })
  })

  it('永久授权从原起始日算满 365000 天，也不会把起始日推后', () => {
    const window = resolveValidityWindow({
      existingStart: '2026-12-01',
      startDate: '2027-08-31',
      endDate: '',
      permanent: true,
      today: TODAY
    })

    expect(window.ok).toBe(true)
    if (window.ok) {
      expect(window.start).toBe('2026-12-01')
      expect(window.end).toBe('3026-04-02')
      expect(validityDays(window.start, window.end) + 1).toBe(365000)
    }
  })
})

describe('isStartLocked', () => {
  it('起始日不晚于今天即锁定', () => {
    expect(isStartLocked('2026-12-02', TODAY)).toBe(true)
    expect(isStartLocked('2026-11-30', TODAY)).toBe(true)
  })

  it('起始日在未来时可编辑', () => {
    expect(isStartLocked('2026-12-03', TODAY)).toBe(false)
    expect(isStartLocked('', TODAY)).toBe(false)
  })
})
