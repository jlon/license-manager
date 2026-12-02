/**
 * 续期窗口计算。
 *
 * 续期弹窗原先用 daterange 起止时间选择器，且禁用今天以前的日期。已生效的授权码
 * 起始日在过去，操作者无法保留它，只能把起始日一起选到未来，于是得到
 * `start == end == 未来某一天` 的窗口。客户端的授权校验是：
 *
 *     if license.start_date > Utc::now() { bail!("signed license is not yet valid") }
 *
 * 整份授权因此被判无效，心跳拒绝更新，设备一直显示旧到期日，而门户按 end_date
 * 显示新期限——两边不一致。
 *
 * 所以续期只能改到期日：已生效（起始日 <= 今天）的授权码必须保留原起始日。
 */

const DAY_MS = 86400000

const PERMANENT_DAYS = 365000

export interface ValidityWindowInput {
  /** 授权码当前的起始日（YYYY-MM-DD），没有则为空串 */
  existingStart: string
  /** 弹窗里选定的起始日，仅在未生效时可改 */
  startDate: string
  /** 弹窗里选定的到期日 */
  endDate: string
  permanent: boolean
  today: Date
}

export type ValidityWindow =
  | { ok: true; start: string; end: string }
  | { ok: false; reason: 'missing' | 'end-before-start' }

export function formatDate(date: Date): string {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

/** 起始日不晚于今天即视为已生效，此时起始日锁定。 */
export function isStartLocked(existingStart: string, today: Date): boolean {
  if (!existingStart) {
    return false
  }
  const start = new Date(`${existingStart}T00:00:00`)
  const midnight = new Date(today.getFullYear(), today.getMonth(), today.getDate())
  return start.getTime() <= midnight.getTime()
}

export function resolveValidityWindow(input: ValidityWindowInput): ValidityWindow {
  const lockedStart = isStartLocked(input.existingStart, input.today)
  const start = lockedStart ? input.existingStart : input.startDate

  if (input.permanent) {
    const from = start || formatDate(input.today)
    const end = new Date(`${from}T00:00:00`)
    end.setDate(end.getDate() + PERMANENT_DAYS - 1)
    return { ok: true, start: from, end: formatDate(end) }
  }

  if (!start || !input.endDate) {
    return { ok: false, reason: 'missing' }
  }
  if (new Date(`${input.endDate}T00:00:00`).getTime() <= new Date(`${start}T00:00:00`).getTime()) {
    return { ok: false, reason: 'end-before-start' }
  }
  return { ok: true, start, end: input.endDate }
}

/** 授权期限天数，用于判断是否已被设为永久。 */
export function validityDays(start: string, end: string): number {
  if (!start || !end) {
    return 0
  }
  return Math.round((new Date(`${end}T00:00:00`).getTime() - new Date(`${start}T00:00:00`).getTime()) / DAY_MS)
}

export { PERMANENT_DAYS }
