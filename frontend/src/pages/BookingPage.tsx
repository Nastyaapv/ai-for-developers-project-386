import { useEffect, useState } from 'react';
import {
  Alert,
  Anchor,
  Button,
  Card,
  Container,
  Group,
  Loader,
  SimpleGrid,
  Stack,
  Text,
  Title,
} from '@mantine/core';
import { Link } from 'react-router-dom';
import { listEventTypes, type EventType } from '../client';
import { routes } from '../routes';

export function BookingPage() {
  const [eventTypes, setEventTypes] = useState<EventType[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [reloadKey, setReloadKey] = useState(0);

  useEffect(() => {
    let cancelled = false;

    listEventTypes()
      .then((result) => {
        if (cancelled) return;
        if (result.error !== undefined) {
          setError('Не удалось загрузить типы встреч');
          setEventTypes([]);
        } else {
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
              {eventTypes.map((eventType) => (
                <Card key={eventType.id} withBorder radius="md" padding="lg">
                  <Stack gap="xs">
                    <Text fw={600}>{eventType.title}</Text>
                    {eventType.description && (
                      <Text size="sm" c="dimmed">
                        {eventType.description}
                      </Text>
                    )}
                    <Text size="sm">{eventType.durationMinutes} мин</Text>
                  </Stack>
                </Card>
              ))}
            </SimpleGrid>
          </Stack>
        )}

        <Anchor component={Link} to={routes.home}>
          На главную
        </Anchor>
      </Stack>
    </Container>
  );
}
