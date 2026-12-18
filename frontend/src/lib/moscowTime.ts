import dayjs from 'dayjs';
import utc from 'dayjs/plugin/utc';

dayjs.extend(utc);

export function moscowTime(value: string) {
  return dayjs.utc(value).utcOffset(180);
}

export function formatMoscowDateTime(value: string) {
  return moscowTime(value).format('DD.MM.YYYY HH:mm');
}
