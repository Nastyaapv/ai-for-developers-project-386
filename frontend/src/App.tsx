import { useEffect, useState } from 'react';
import {
  Alert,
  Badge,
  Code,
  Container,
  Group,
  Loader,
  Paper,
  Stack,
  Text,
  Title,
} from '@mantine/core';
import { getHealth } from './client';

type HealthState = { kind: 'loading' } | { kind: 'ok' } | { kind: 'error'; message: string };

export function App() {
  const [health, setHealth] = useState<HealthState>({ kind: 'loading' });

  useEffect(() => {
    let active = true;

    getHealth()
      .then(({ data, error, response }) => {
        if (!active) {
          return;
        }
        if (data?.status === 'ok' && response?.ok) {
          setHealth({ kind: 'ok' });
          return;
        }
        setHealth({
          kind: 'error',
          message: error ? JSON.stringify(error) : `HTTP ${response?.status ?? 'unknown'}`,
        });
      })
      .catch((cause: unknown) => {
        if (active) {
          setHealth({
            kind: 'error',
            message: cause instanceof Error ? cause.message : String(cause),
          });
        }
      });

    return () => {
      active = false;
    };
  }, []);

  return (
    <Container size="sm" py="xl">
      <Stack gap="lg">
        <div>
          <Title order={1}>Календарь звонков</Title>
          <Text c="dimmed">Сервис бронирования календаря</Text>
        </div>

        <Paper withBorder p="lg" radius="md">
          <Stack gap="sm">
            <Text fw={600}>Состояние API</Text>
            {health.kind === 'loading' && (
              <Group gap="sm">
                <Loader size="sm" />
                <Text>Проверяем соединение…</Text>
              </Group>
            )}
            {health.kind === 'ok' && (
              <Group gap="sm">
                <Badge color="teal">ok</Badge>
                <Text>Бэкенд отвечает на /health</Text>
              </Group>
            )}
            {health.kind === 'error' && (
              <Alert color="red" title="Бэкенд недоступен">
                <Code>{health.message}</Code>
              </Alert>
            )}
          </Stack>
        </Paper>
      </Stack>
    </Container>
  );
}
