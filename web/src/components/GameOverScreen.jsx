import React from 'react';
import {
  Box,
  VStack,
  Heading,
  Text,
  Button,
  Container,
  Flex,
  Badge,
  Stat,
  StatLabel,
  StatNumber,
  StatGroup,
} from '@chakra-ui/react';
import { motion } from 'framer-motion';

const MotionBox = motion(Box);
const MotionHeading = motion(Heading);

function GameOverScreen({ gameState, onReturnToMenu }) {
  const player1 = gameState.players[0];
  const player2 = gameState.players[1];

  let winnerText = "It's a Draw!";
  let winnerColor = 'gray.400';
  let winnerGradient = 'linear(to-r, gray.400, gray.500)';

  if (gameState.winner === 1) {
    winnerText = 'Player 1 Wins!';
    winnerColor = 'green.400';
    winnerGradient = 'linear(to-r, green.400, green.600)';
  } else if (gameState.winner === 2) {
    winnerText = 'Player 2 Wins!';
    winnerColor = 'red.400';
    winnerGradient = 'linear(to-r, red.400, red.600)';
  }

  return (
    <Container maxW="container.md" h="100vh" centerContent>
      <Flex
        direction="column"
        align="center"
        justify="center"
        h="100%"
        w="100%"
        gap={8}
      >
        <VStack spacing={4}>
          <MotionHeading
            as="h1"
            size="2xl"
            color="accent.400"
            initial={{ opacity: 0, scale: 0.5 }}
            animate={{ opacity: 1, scale: 1 }}
            transition={{ duration: 0.5, ease: 'easeOut' }}
          >
            GAME OVER
          </MotionHeading>

          <MotionBox
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: 0.3, duration: 0.5 }}
          >
            <Heading
              as="h2"
              size="xl"
              bgGradient={winnerGradient}
              bgClip="text"
            >
              {winnerText}
            </Heading>
          </MotionBox>
        </VStack>

        <MotionBox
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.5, duration: 0.5 }}
          w="100%"
        >
          <Box
            bg="game.surface"
            p={6}
            borderRadius="lg"
            border="1px solid"
            borderColor="game.border"
          >
            <VStack spacing={6}>
              <Heading size="md" color="gray.300">
                Final Scores
              </Heading>

              <Flex w="100%" justify="space-around" gap={8}>
                <VStack
                  p={4}
                  bg={player1.score >= player2.score ? 'green.900' : 'transparent'}
                  borderRadius="lg"
                  flex={1}
                >
                  <Badge colorScheme="green" fontSize="lg" px={4} py={1}>
                    Player 1
                  </Badge>
                  <Text color="green.400" fontSize="4xl" fontWeight="bold">
                    {player1.score}
                  </Text>
                  <Text color="gray.400" fontSize="sm">
                    points
                  </Text>
                </VStack>

                <VStack
                  p={4}
                  bg={player2.score >= player1.score ? 'red.900' : 'transparent'}
                  borderRadius="lg"
                  flex={1}
                >
                  <Badge colorScheme="red" fontSize="lg" px={4} py={1}>
                    Player 2
                  </Badge>
                  <Text color="red.400" fontSize="4xl" fontWeight="bold">
                    {player2.score}
                  </Text>
                  <Text color="gray.400" fontSize="sm">
                    points
                  </Text>
                </VStack>
              </Flex>

              <Box w="100%" pt={4} borderTop="1px solid" borderColor="game.border">
                <StatGroup>
                  <Stat textAlign="center">
                    <StatLabel color="gray.400">Round Reached</StatLabel>
                    <StatNumber color="accent.400">{gameState.round}</StatNumber>
                  </Stat>
                  <Stat textAlign="center">
                    <StatLabel color="gray.400">Stars Collected</StatLabel>
                    <StatNumber color="star.500">
                      {gameState.stars_collected}
                    </StatNumber>
                  </Stat>
                </StatGroup>
              </Box>
            </VStack>
          </Box>
        </MotionBox>

        <MotionBox
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ delay: 0.8, duration: 0.5 }}
        >
          <Button
            variant="game"
            size="lg"
            px={8}
            onClick={onReturnToMenu}
          >
            Return to Menu
          </Button>
        </MotionBox>
      </Flex>
    </Container>
  );
}

export default GameOverScreen;
