import { Anchor, Container, Stack, Text, Title } from '@mantine/core';
import { Link } from 'react-router-dom';
import { routes } from '../routes';

export function BookingPage() {
  return (
    <Container size="md" py="xl">
      <Stack gap="md">
        <Title order={1}>Бронирование</Title>
        <Text c="dimmed">
          Здесь можно будет выбрать тип встречи и свободный слот в календаре. Страница появится на
          следующем шаге.
        </Text>
        <Anchor component={Link} to={routes.home}>
          На главную
        </Anchor>
      </Stack>
    </Container>
  );
}
