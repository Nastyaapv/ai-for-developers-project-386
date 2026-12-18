import { useEffect, useMemo, useState } from 'react';
import {
  Alert,
  Anchor,
  Button,
  Card,
  Container,
  Group,
  Loader,
  Modal,
  SimpleGrid,
  Stack,
  Text,
  Textarea,
  TextInput,
  Title,
} from '@mantine/core';
import { DatePicker } from '@mantine/dates';
import dayjs from 'dayjs';
import utc from 'dayjs/plugin/utc';
import { Link } from 'react-router-dom';
import {
  createBooking,
  getBooking,
  listEventTypeSlots,
  listEventTypes,
  type Booking,
  type EventType,
  type Problem,
  type Slot,
} from '../client';
import { ProblemAlert } from '../components/ProblemAlert';
import { asProblem } from '../lib/problem';
import { routes } from '../routes';

dayjs.extend(utc);

const initialCalendarDate = new Date();

function moscowTime(value: string) {
  return dayjs.utc(value).utcOffset(180);
}

function formatMoscowDateTime(value: string) {
  return moscowTime(value).format('DD.MM.YYYY HH:mm');
}

export function BookingPage() {
  const [eventTypes, setEventTypes] = useState<EventType[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [reloadKey, setReloadKey] = useState(0);

  const [selectedTypeId, setSelectedTypeId] = useState<string | null>(null);
  const [slots, setSlots] = useState<Slot[]>([]);
  const [slotsLoading, setSlotsLoading] = useState(false);
  const [slotsError, setSlotsError] = useState<string | null>(null);
  const [slotsReloadKey, setSlotsReloadKey] = useState(0);
  const [selectedDate, setSelectedDate] = useState<string | null>(null);
  const [selectedSlot, setSelectedSlot] = useState<Slot | null>(null);

  const [guestName, setGuestName] = useState('');
  const [guestEmail, setGuestEmail] = useState('');
  const [guestComment, setGuestComment] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [problem, setProblem] = useState<Problem | null>(null);
  const [confirmation, setConfirmation] = useState<Booking | null>(null);

  useEffect(() => {
    let cancelled = false;

    listEventTypes()
      .then((result) => {
        if (cancelled) return;
        if (result.error !== undefined) {
          setError('Не удалось загрузить типы встреч');
          setEventTypes([]);
        } else {
          setError(null);
          setEventTypes(result.data ?? []);
        }
      })
      .catch(() => {
        if (!cancelled) {
          setError('Не удалось загрузить типы встреч');
          setEventTypes([]);
        }
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });

    return () => {
      cancelled = true;
    };
  }, [reloadKey]);

  useEffect(() => {
    if (!selectedTypeId) return;
    let cancelled = false;

    listEventTypeSlots({ path: { id: selectedTypeId } })
      .then((result) => {
        if (cancelled) return;
        if (result.error !== undefined) {
          setSlotsError('Не удалось загрузить слоты');
          setSlots([]);
        } else {
          setSlotsError(null);
          setSlots(result.data ?? []);
        }
      })
      .catch(() => {
        if (!cancelled) {
          setSlotsError('Не удалось загрузить слоты');
          setSlots([]);
        }
      })
      .finally(() => {
        if (!cancelled) setSlotsLoading(false);
      });

    return () => {
      cancelled = true;
    };
  }, [selectedTypeId, slotsReloadKey]);

  const selectedType = eventTypes.find((item) => item.id === selectedTypeId) ?? null;

  const availableDates = useMemo(
    () => new Set(slots.map((slot) => slot.start.slice(0, 10))),
    [slots],
  );

  const daySlots = useMemo(
    () => (selectedDate ? slots.filter((slot) => slot.start.slice(0, 10) === selectedDate) : []),
    [selectedDate, slots],
  );

  const reloadSlots = () => {
    setSlotsLoading(true);
    setSlotsError(null);
    setSlotsReloadKey((key) => key + 1);
  };

  const selectType = (id: string) => {
    setSelectedTypeId(id);
    setSelectedDate(null);
    setSelectedSlot(null);
    setConfirmation(null);
    setSlots([]);
    setSlotsError(null);
    setSlotsLoading(true);
    setSlotsReloadKey((key) => key + 1);
  };

  const submitBooking = async () => {
    if (!selectedType || !selectedSlot) return;
    setSubmitting(true);
    setProblem(null);
    try {
      const result = await createBooking({
        body: {
          eventTypeId: selectedType.id,
          start: selectedSlot.start,
          guestName,
          guestEmail,
          guestComment: guestComment.trim() === '' ? undefined : guestComment,
        },
      });
      if (result.error !== undefined) {
        const apiProblem = asProblem(result.error);
        setProblem(apiProblem);
        if (apiProblem.type === 'slot_taken') {
          setSelectedSlot(null);
          reloadSlots();
        }
        return;
      }
      const created = result.data;
      if (!created) {
        setProblem(asProblem(null));
        return;
      }
      let booking = created;
      try {
        const fetched = await getBooking({ path: { id: created.id } });
        if (fetched.error === undefined && fetched.data) {
          booking = fetched.data;
        }
      } catch {
        booking = created;
      }
      setConfirmation(booking);
      setSelectedSlot(null);
      setGuestName('');
      setGuestEmail('');
      setGuestComment('');
    } catch {
      setProblem(asProblem(null));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Container size="md" py="xl">
      <Stack gap="lg">
        <Title order={1}>Бронирование</Title>

        {loading && (
          <Group gap="sm" role="status">
            <Loader size="sm" />
            <Text c="dimmed">Загружаем типы встреч…</Text>
          </Group>
        )}

        {!loading && error && (
          <Alert color="red" title={error}>
            <Button
              variant="light"
              color="red"
              mt="sm"
              onClick={() => {
                setLoading(true);
                setError(null);
                setReloadKey((key) => key + 1);
              }}
            >
              Повторить
            </Button>
          </Alert>
        )}

        {!loading && !error && eventTypes.length === 0 && (
          <Text c="dimmed">Пока нет активных типов встреч.</Text>
        )}

        {!loading && !error && eventTypes.length > 0 && (
          <Stack gap="sm">
            <Title order={2}>Выберите тип встречи</Title>
            <SimpleGrid cols={{ base: 1, sm: 3 }} spacing="md">
              {eventTypes.map((eventType) => {
                const selected = eventType.id === selectedTypeId;
                return (
                  <Card key={eventType.id} withBorder radius="md" padding="lg">
                    <Stack gap="xs" h="100%" justify="space-between">
                      <Stack gap="xs">
                        <Text fw={600}>{eventType.title}</Text>
                        {eventType.description && (
                          <Text size="sm" c="dimmed">
                            {eventType.description}
                          </Text>
                        )}
                        <Text size="sm">{eventType.durationMinutes} мин</Text>
                      </Stack>
                      <Button
                        size="xs"
                        variant={selected ? 'filled' : 'light'}
                        aria-label={`Выбрать тип «${eventType.title}»`}
                        onClick={() => selectType(eventType.id)}
                      >
                        {selected ? 'Выбран' : 'Выбрать'}
                      </Button>
                    </Stack>
                  </Card>
                );
              })}
            </SimpleGrid>
          </Stack>
        )}

        {confirmation && selectedType && (
          <Card withBorder radius="md" padding="lg" data-testid="booking-confirmation">
            <Stack gap="xs">
              <Title order={2}>Вы забронировали звонок</Title>
              <Text>
                Тип встречи: <strong>{selectedType.title}</strong>
              </Text>
              <Text>
                Время: {formatMoscowDateTime(confirmation.start)}–
                {moscowTime(confirmation.end).format('HH:mm')} (МСК)
              </Text>
              <Text>
                Гость: {confirmation.guestName}, {confirmation.guestEmail}
              </Text>
              {confirmation.guestComment && <Text>Комментарий: {confirmation.guestComment}</Text>}
            </Stack>
          </Card>
        )}

        {selectedType && !confirmation && (
          <Stack gap="md">
            <Title order={2}>Выберите день</Title>
            {slotsLoading && (
              <Group gap="sm" role="status">
                <Loader size="sm" />
                <Text c="dimmed">Загружаем слоты…</Text>
              </Group>
            )}
            {!slotsLoading && slotsError && (
              <Alert color="red" title={slotsError}>
                <Button variant="light" color="red" mt="sm" onClick={reloadSlots}>
                  Повторить
                </Button>
              </Alert>
            )}
            {!slotsLoading && !slotsError && (
              <>
                <DatePicker
                  value={selectedDate}
                  onChange={(value) => {
                    setSelectedDate(value);
                    setSelectedSlot(null);
                  }}
                  excludeDate={(date) => !availableDates.has(date)}
                  getDayAriaLabel={(date) => dayjs(date).format('DD.MM.YYYY')}
                  defaultDate={initialCalendarDate}
                  aria-label="Календарь свободных слотов"
                />
                {!selectedDate && slots.length === 0 && (
                  <Text c="dimmed">Нет свободных слотов</Text>
                )}
                {!selectedDate && slots.length > 0 && (
                  <Text c="dimmed">Выберите день в календаре</Text>
                )}
                {selectedDate && (
                  <Stack gap="sm">
                    <Title order={3}>
                      Свободные слоты на {dayjs(selectedDate).format('DD.MM.YYYY')}
                    </Title>
                    {daySlots.length === 0 ? (
                      <Text c="dimmed">Нет свободных слотов</Text>
                    ) : (
                      <Group gap="xs">
                        {daySlots.map((slot) => (
                          <Button
                            key={slot.start}
                            variant={selectedSlot?.start === slot.start ? 'filled' : 'light'}
                            aria-label={`Слот ${moscowTime(slot.start).format('HH:mm')}`}
                            onClick={() => setSelectedSlot(slot)}
                          >
                            {moscowTime(slot.start).format('HH:mm')}–
                            {moscowTime(slot.end).format('HH:mm')}
                          </Button>
                        ))}
                      </Group>
                    )}
                  </Stack>
                )}
              </>
            )}
          </Stack>
        )}

        {selectedType && selectedSlot && !confirmation && (
          <Card withBorder radius="md" padding="lg">
            <form
              onSubmit={(event) => {
                event.preventDefault();
                void submitBooking();
              }}
            >
              <Stack gap="md">
                <Title order={3}>Ваши данные</Title>
                <Text size="sm" c="dimmed">
                  {selectedType.title}, {formatMoscowDateTime(selectedSlot.start)}–
                  {moscowTime(selectedSlot.end).format('HH:mm')} (МСК)
                </Text>
                <TextInput
                  label="Имя"
                  value={guestName}
                  onChange={(event) => setGuestName(event.currentTarget.value)}
                  required
                />
                <TextInput
                  label="Email"
                  type="email"
                  value={guestEmail}
                  onChange={(event) => setGuestEmail(event.currentTarget.value)}
                  required
                />
                <Textarea
                  label="Комментарий"
                  value={guestComment}
                  onChange={(event) => setGuestComment(event.currentTarget.value)}
                />
                <Group justify="flex-end">
                  <Button type="submit" loading={submitting}>
                    Забронировать
                  </Button>
                </Group>
              </Stack>
            </form>
          </Card>
        )}

        <Anchor component={Link} to={routes.home}>
          На главную
        </Anchor>
      </Stack>

      <Modal
        opened={problem !== null}
        onClose={() => setProblem(null)}
        title={problem?.title ?? 'Ошибка'}
      >
        {problem && (
          <Stack gap="md">
            <ProblemAlert problem={problem} />
            {problem.existingBooking && (
              <Text>
                Существующая запись: {formatMoscowDateTime(problem.existingBooking.start)}–
                {moscowTime(problem.existingBooking.end).format('HH:mm')} (МСК)
              </Text>
            )}
            {problem.type === 'slot_taken' && (
              <Text size="sm" c="dimmed">
                Список свободных слотов обновлён.
              </Text>
            )}
            <Group justify="flex-end">
              {(problem.status >= 500 || problem.type === 'unknown') && (
                <Button onClick={() => void submitBooking()} loading={submitting}>
                  Повторить
                </Button>
              )}
              <Button variant="default" onClick={() => setProblem(null)}>
                Закрыть
              </Button>
            </Group>
          </Stack>
        )}
      </Modal>
    </Container>
  );
}
