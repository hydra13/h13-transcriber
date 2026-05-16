import { motion } from 'motion/react'

import { formatPercent } from '../../lib/format'

type ProgressProps = {
  value: number
  label: string
}

export function Progress({ value, label }: ProgressProps) {
  const clamped = Math.max(0, Math.min(1, value))
  const percent = formatPercent(clamped)
  const percentValue = Math.round(clamped * 100)

  return (
    <div className="grid gap-1">
      <div className="flex items-center justify-between gap-3 text-xs text-zinc-500">
        <span className="truncate">{label}</span>
        <span className="font-medium tabular-nums text-zinc-700">{percent}</span>
      </div>
      <div
        aria-label={label}
        aria-valuemax={100}
        aria-valuemin={0}
        aria-valuenow={percentValue}
        aria-valuetext={percent}
        className="h-2 overflow-hidden rounded-full bg-zinc-200"
        role="progressbar"
      >
        <motion.div
          className="h-full rounded-full bg-emerald-500"
          initial={false}
          animate={{ width: `${clamped * 100}%` }}
          transition={{ stiffness: 80, damping: 20, type: 'spring' }}
        />
      </div>
    </div>
  )
}
