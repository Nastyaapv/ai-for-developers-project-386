import { Alert, Stack, Text } from '@mantine/core';
import type { Problem } from '../client';

export function ProblemAlert({ problem }: { problem: Problem }) {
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
