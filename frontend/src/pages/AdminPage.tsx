import { useEffect, useState } from 'react';
import {
  Alert,
  Button,
  Container,
  Group,
  Loader,
  Modal,
  NumberInput,
  Stack,
  Table,
  Tabs,
  Text,
  Textarea,
  TextInput,
  Title,
} from '@mantine/core';
import {
  archiveEventType,
  createEventType,
  listAdminEventTypes,
  updateEventType,
  type EventType,
  type Problem,
} from '../client';

type FormState = {
  title: string;
  description: string;
  durationMinutes: number;
};

const emptyForm: FormState = { title: '', description: '', durationMinutes: 30 };

function asProblem(value: unknown): Problem {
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

function ProblemAlert({ problem }: { problem: Problem }) {
  return (
    <Alert color={problem.type === 'validation_failed' ? 'orange' : 'red'} title={problem.title}>
      <Stack gap={4}>
        <Text size="sm">{problem.detail}</Text>
        {problem.errors?.map((item) => (
          <Text key={item.field} size="sm">
            {item.field}: {item.message}
          </Text>
        ))}
      </Stack>
    </Alert>
  );
}

export function AdminPage() {
  const [eventTypes, setEventTypes] = useState<EventType[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [reloadKey, setReloadKey] = useState(0);

  const [formOpened, setFormOpened] = useState(false);
  const [editing, setEditing] = useState<EventType | null>(null);
  const [form, setForm] = useState<FormState>(emptyForm);
  const [formProblem, setFormProblem] = useState<Problem | null>(null);
  const [saving, setSaving] = useState(false);

  const [archiveTarget, setArchiveTarget] = useState<EventType | null>(null);
  const [archiveProblem, setArchiveProblem] = useState<Problem | null>(null);

  useEffect(() => {
    let cancelled = false;

    listAdminEventTypes()
      .then((result) => {
        if (cancelled) return;
        if (result.error !== undefined) {
          setLoadError('Не удалось загрузить типы встреч');
          setEventTypes([]);
        } else {
          setLoadError(null);
          setEventTypes(result.data ?? []);
        }
      })
      .catch(() => {
        if (!cancelled) {
          setLoadError('Не удалось загрузить типы встреч');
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

  const reload = () => setReloadKey((key) => key + 1);

  const openCreate = () => {
    setEditing(null);
    setForm(emptyForm);
    setFormProblem(null);
    setFormOpened(true);
  };

  const openEdit = (item: EventType) => {
    setEditing(item);
    setForm({
      title: item.title,
      description: item.description ?? '',
      durationMinutes: item.durationMinutes,
    });
    setFormProblem(null);
    setFormOpened(true);
  };

  const submitForm = async () => {
    setSaving(true);
    setFormProblem(null);
    const payload = {
      title: form.title,
      description: form.description === '' ? undefined : form.description,
      durationMinutes: form.durationMinutes,
    };
    try {
      const result = editing
        ? await updateEventType({ path: { id: editing.id }, body: payload })
        : await createEventType({ body: payload });
      if (result.error !== undefined) {
        setFormProblem(asProblem(result.error));
        return;
      }
      setFormOpened(false);
      reload();
    } catch {
      setFormProblem(asProblem(null));
    } finally {
      setSaving(false);
    }
  };

  const confirmArchive = async () => {
    if (!archiveTarget) return;
    setArchiveProblem(null);
    try {
      const result = await archiveEventType({ path: { id: archiveTarget.id } });
      if (result.error !== undefined) {
        setArchiveProblem(asProblem(result.error));
        return;
      }
      setArchiveTarget(null);
      reload();
    } catch {
      setArchiveProblem(asProblem(null));
    }
  };

  const activeTypes = eventTypes.filter((item) => !item.archived);
  const archivedTypes = eventTypes.filter((item) => item.archived);

  return (
    <Container size="lg" py="xl">
      <Stack gap="lg">
        <Title order={1}>Календарь владельца</Title>

        <Tabs defaultValue="event-types">
          <Tabs.List>
            <Tabs.Tab value="event-types">Типы встреч</Tabs.Tab>
            <Tabs.Tab value="bookings">Встречи</Tabs.Tab>
          </Tabs.List>

          <Tabs.Panel value="event-types" pt="md">
            <Stack gap="lg">
              {loading && (
                <Group gap="sm" role="status">
                  <Loader size="sm" />
                  <Text c="dimmed">Загружаем типы встреч…</Text>
                </Group>
              )}

              {!loading && loadError && (
                <Alert color="red" title={loadError}>
                  <Button
                    variant="light"
                    color="red"
                    mt="sm"
                    onClick={() => {
                      setLoading(true);
                      setLoadError(null);
                      reload();
                    }}
                  >
                    Повторить
                  </Button>
                </Alert>
              )}

              {!loading && !loadError && (
                <>
                  <Group justify="space-between">
                    <Title order={2}>Активные</Title>
                    <Button onClick={openCreate}>Создать тип встречи</Button>
                  </Group>

                  {activeTypes.length === 0 ? (
                    <Text c="dimmed">Пока нет активных типов встреч.</Text>
                  ) : (
                    <Table>
                      <Table.Thead>
                        <Table.Tr>
                          <Table.Th>Название</Table.Th>
                          <Table.Th>Описание</Table.Th>
                          <Table.Th>Длительность</Table.Th>
                          <Table.Th>Действия</Table.Th>
                        </Table.Tr>
                      </Table.Thead>
                      <Table.Tbody>
                        {activeTypes.map((item) => (
                          <Table.Tr key={item.id}>
                            <Table.Td>{item.title}</Table.Td>
                            <Table.Td>{item.description ?? '—'}</Table.Td>
                            <Table.Td>{item.durationMinutes} мин</Table.Td>
                            <Table.Td>
                              <Group gap="xs">
                                <Button size="xs" variant="light" onClick={() => openEdit(item)}>
                                  Редактировать
                                </Button>
                                <Button
                                  size="xs"
                                  variant="light"
                                  color="red"
                                  onClick={() => {
                                    setArchiveProblem(null);
                                    setArchiveTarget(item);
                                  }}
                                >
                                  Архивировать
                                </Button>
                              </Group>
                            </Table.Td>
                          </Table.Tr>
                        ))}
                      </Table.Tbody>
                    </Table>
                  )}

                  <Stack gap="sm">
                    <Title order={2}>Архивные</Title>
                    {archivedTypes.length === 0 ? (
                      <Text c="dimmed">Архивных типов встреч нет.</Text>
                    ) : (
                      <Table>
                        <Table.Thead>
                          <Table.Tr>
                            <Table.Th>Название</Table.Th>
                            <Table.Th>Описание</Table.Th>
                            <Table.Th>Длительность</Table.Th>
                          </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                          {archivedTypes.map((item) => (
                            <Table.Tr key={item.id}>
                              <Table.Td>{item.title}</Table.Td>
                              <Table.Td>{item.description ?? '—'}</Table.Td>
                              <Table.Td>{item.durationMinutes} мин</Table.Td>
                            </Table.Tr>
                          ))}
                        </Table.Tbody>
                      </Table>
                    )}
                  </Stack>
                </>
              )}
            </Stack>
          </Tabs.Panel>

          <Tabs.Panel value="bookings" pt="md">
            <Text c="dimmed">Здесь появится список предстоящих встреч.</Text>
          </Tabs.Panel>
        </Tabs>
      </Stack>

      <Modal
        opened={formOpened}
        onClose={() => setFormOpened(false)}
        title={editing ? 'Редактировать тип встречи' : 'Новый тип встречи'}
      >
        <Stack gap="md">
          {formProblem && <ProblemAlert problem={formProblem} />}
          <TextInput
            label="Название"
            value={form.title}
            onChange={(event) => setForm({ ...form, title: event.currentTarget.value })}
            required
          />
          <Textarea
            label="Описание"
            value={form.description}
            onChange={(event) => setForm({ ...form, description: event.currentTarget.value })}
          />
          <NumberInput
            label="Длительность, минут"
            value={form.durationMinutes}
            onChange={(value) =>
              setForm({ ...form, durationMinutes: typeof value === 'number' ? value : 0 })
            }
            min={5}
            max={480}
            required
          />
          <Group justify="flex-end">
            <Button variant="default" onClick={() => setFormOpened(false)}>
              Отмена
            </Button>
            <Button onClick={submitForm} loading={saving}>
              Сохранить
            </Button>
          </Group>
        </Stack>
      </Modal>

      <Modal
        opened={archiveTarget !== null}
        onClose={() => setArchiveTarget(null)}
        title="Архивировать тип встречи?"
      >
        <Stack gap="md">
          {archiveProblem && <ProblemAlert problem={archiveProblem} />}
          <Text>
            Тип «{archiveTarget?.title}» перестанет показываться гостям. Уже созданные брони
            сохранятся.
          </Text>
          <Group justify="flex-end">
            <Button variant="default" onClick={() => setArchiveTarget(null)}>
              Отмена
            </Button>
            <Button color="red" onClick={confirmArchive}>
              Архивировать тип
            </Button>
          </Group>
        </Stack>
      </Modal>
    </Container>
  );
}
