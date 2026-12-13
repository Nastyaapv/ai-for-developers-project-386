import { Button, Container, Group, Paper, SimpleGrid, Stack, Text, Title } from '@mantine/core';
import { Link } from 'react-router-dom';

const steps = [
  {
    title: 'Выберите тип встречи',
    description: 'Название, описание и длительность звонка задаёт владелец календаря.',
  },
  {
    title: 'Выберите свободный слот',
    description: 'В календаре видно свободное время на ближайшие две недели.',
  },
  {
    title: 'Забронируйте звонок',
    description: 'Подтвердите время — слот закрепляется за вами.',
  },
];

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
            <Paper key={step.title} withBorder p="lg" radius="md">
              <Stack gap="xs">
                <Text c="dimmed" fw={700} size="sm">
                  Шаг {index + 1}
                </Text>
                <Text fw={600}>{step.title}</Text>
                <Text c="dimmed" size="sm">
                  {step.description}
                </Text>
              </Stack>
            </Paper>
          ))}
        </SimpleGrid>

        <Group>
          <Button component={Link} to="/booking" size="md">
            Забронировать
          </Button>
        </Group>
      </Stack>
    </Container>
  );
}
