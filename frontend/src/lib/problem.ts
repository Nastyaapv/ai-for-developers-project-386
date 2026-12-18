import type { Problem } from '../client';

export function asProblem(value: unknown): Problem {
  if (value && typeof value === 'object') {
    const candidate = value as Partial<Problem>;
    return {
      type: candidate.type ?? 'unknown',
      title: candidate.title ?? 'Ошибка',
      status: candidate.status ?? 0,
      detail: candidate.detail ?? 'Не удалось выполнить запрос.',
      errors: candidate.errors,
      existingBooking: candidate.existingBooking,
    };
  }
  return {
    type: 'unknown',
    title: 'Ошибка',
    status: 0,
    detail: 'Не удалось выполнить запрос.',
  };
}
