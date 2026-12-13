import { Button, Container, Group, Paper, SimpleGrid, Stack, Text, Title } from '@mantine/core';
import { Link } from 'react-router-dom';
import { routes } from '../routes';

const steps = ['Выберите тип встречи', 'Выберите свободный слот', 'Забронируйте звонок'];

export function HomePage() {
  return (
    <Container size="md" py="xl">
      <Stack gap="xl">
        <Stack gap="sm">
          <Title order={1}>Календарь звонков</Title>
          <Text c="dimmed" size="lg">
            Владелец календаря публикует свободное время, гость выбирает слот и бронирует звонок.
          </Text>
        </Stack>

        <SimpleGrid cols={{ base: 1, sm: 3 }} spacing="md">
          {steps.map((step, index) => (
            <Paper key={step} withBorder p="lg" radius="md">
              <Stack gap="xs">
                <Text c="dimmed" fw={700} size="sm">
                  Шаг {index + 1}
                </Text>
                <Text fw={600}>{step}</Text>
              </Stack>
            </Paper>
          ))}
        </SimpleGrid>

        <Group>
          <Button component={Link} to={routes.booking} size="md">
            Забронировать
          </Button>
        </Group>
      </Stack>
    </Container>
  );
}
