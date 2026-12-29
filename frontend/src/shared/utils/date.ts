export function formatDateIndo(dateStr: string | Date | null | undefined): string {
  if (!dateStr) return '-';
  const d = new Date(dateStr);
  if (isNaN(d.getTime())) return '-';

  return new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  }).format(d);
}

export function formatDateTimeIndo(dateStr: string | Date | null | undefined): string {
  if (!dateStr) return '-';
  const d = new Date(dateStr);
  if (isNaN(d.getTime())) return '-';

  return new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  }).format(d);
}

export function formatRelativeDeadline(deadlineStr: string): { label: string; isUrgent: boolean; isOverdue: boolean } {
  if (!deadlineStr) return { label: '-', isUrgent: false, isOverdue: false };
  const deadline = new Date(deadlineStr);
  if (Number.isNaN(deadline.getTime())) {
    return { label: '-', isUrgent: false, isOverdue: false };
  }
  const today = new Date();
  today.setHours(0, 0, 0, 0);
  deadline.setHours(0, 0, 0, 0);

  const diffTime = deadline.getTime() - today.getTime();
  const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));

  if (diffDays < 0) {
    return { label: `Lewat ${Math.abs(diffDays)} Hari`, isUrgent: true, isOverdue: true };
  } else if (diffDays === 0) {
    return { label: 'Hari Ini', isUrgent: true, isOverdue: false };
  } else if (diffDays <= 3) {
    return { label: `${diffDays} Hari Lagi`, isUrgent: true, isOverdue: false };
  }
  return { label: `${diffDays} Hari Lagi`, isUrgent: false, isOverdue: false };
}
