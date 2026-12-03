import { describe, expect, it } from 'vitest'
import { addDays, daysBetween, formatDate, hours, invoiceTone, money, paymentTone, relativeDue } from './format'

describe('money', () => {
  it('formats MYR with thousands separators and 2 decimals', () => {
    expect(money(1234)).toBe('RM\u00A01,234.00')
    expect(money(0.5)).toBe('RM\u00A00.50')
    expect(money(1234567.891)).toBe('RM\u00A01,234,567.89')
  })
  it('handles negatives and empty values', () => {
    expect(money(-50)).toBe('-RM\u00A050.00')
    expect(money(null)).toBe('RM\u00A00.00')
  })
})

describe('dates', () => {
  it('formats en-MY dates without timezone drift', () => {
    expect(formatDate('2026-12-03')).toBe('3 Dec 2026')
    expect(formatDate('2026-01-01', { year: false })).toBe('1 Jan')
    expect(formatDate(null)).toBe('—')
  })
  it('counts days and describes due dates', () => {
    expect(daysBetween('2026-12-01', '2026-12-04')).toBe(3)
    expect(relativeDue('2026-11-30', '2026-12-03')).toBe('3 days late')
    expect(relativeDue('2026-12-02', '2026-12-03')).toBe('1 day late')
    expect(relativeDue('2026-12-03', '2026-12-03')).toBe('Due today')
    expect(relativeDue('2026-12-04', '2026-12-03')).toBe('Due tomorrow')
    expect(relativeDue('2026-12-10', '2026-12-03')).toBe('In 7 days')
    expect(relativeDue(null, '2026-12-03')).toBe('No due date')
  })
  it('adds days across month ends', () => {
    expect(addDays('2026-12-30', 3)).toBe('2027-01-02')
  })
})

describe('status tones', () => {
  it('overdue wins over stored status', () => {
    expect(paymentTone({ status: 'sent', overdue: true })).toEqual({ label: 'Overdue', tone: 'overdue' })
    expect(invoiceTone({ status: 'paid', overdue: false }).label).toBe('Paid')
  })
  it('formats hours', () => {
    expect(hours(1.5)).toBe('1.5 h')
    expect(hours(2)).toBe('2 h')
  })
})
