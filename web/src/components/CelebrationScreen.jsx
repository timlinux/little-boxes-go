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
  HStack,
} from '@chakra-ui/react';
import { motion } from 'framer-motion';

const MotionBox = motion(Box);
const MotionHeading = motion(Heading);

function CelebrationScreen({ gameState, onNextRound, onQuit }) {
  const player1 = gameState.players[0];
  const player2 = gameState.players[1];

  // Array of celebration messages
  const celebrations = [
    '⭐ Amazing! ⭐',
    '🌟 Stellar Performance! 🌟',
    '✨ Outstanding! ✨',
    '💫 Brilliant! 💫',
    '🎯 Perfect Round! 🎯',
  ];

  const randomCelebration = celebrations[Math.floor(Math.random() * celebrations.length)];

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
            bgGradient="linear(to-r, star.500, brand.500)"
            bgClip="text"
            initial={{ opacity: 0, scale: 0.5, rotate: -10 }}
            animate={{ opacity: 1, scale: 1, rotate: 0 }}
            transition={{ duration: 0.6, ease: 'easeOut' }}
          >
            ROUND {gameState.round} COMPLETE!
          </MotionHeading>

          <MotionBox
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: 0.3, duration: 0.5 }}
          >
            <Text color="accent.400" fontSize="2xl">
              {randomCelebration}
            </Text>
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
                Current Standings
              </Heading>

              <Flex w="100%" justify="space-around" gap={8}>
                <VStack flex={1}>
                  <Badge colorScheme="green" fontSize="md" px={3} py={1}>
                    Player 1
                  </Badge>
                  <Text color="green.400" fontSize="3xl" fontWeight="bold">
                    {player1.score}
                  </Text>
                  <Text color="gray.400" fontSize="sm">
                    points
                  </Text>
                  <HStack>
                    <Text color="gray.500" fontSize="xs">
                      Health:
                    </Text>
                    <Text
                      color={
                        player1.base_health > 0.6
                          ? 'green.400'
                          : player1.base_health > 0.3
                          ? 'yellow.400'
                          : 'red.400'
                      }
                      fontSize="xs"
                    >
                      {Math.round(player1.base_health * 100)}%
                    </Text>
                  </HStack>
                </VStack>

                <Box
                  w="1px"
                  bg="game.border"
                  alignSelf="stretch"
                />

                <VStack flex={1}>
                  <Badge colorScheme="red" fontSize="md" px={3} py={1}>
                    Player 2
                  </Badge>
                  <Text color="red.400" fontSize="3xl" fontWeight="bold">
                    {player2.score}
                  </Text>
                  <Text color="gray.400" fontSize="sm">
                    points
                  </Text>
                  <HStack>
                    <Text color="gray.500" fontSize="xs">
                      Health:
                    </Text>
                    <Text
                      color={
                        player2.base_health > 0.6
                          ? 'green.400'
                          : player2.base_health > 0.3
                          ? 'yellow.400'
                          : 'red.400'
                      }
                      fontSize="xs"
                    >
                      {Math.round(player2.base_health * 100)}%
                    </Text>
                  </HStack>
                </VStack>
              </Flex>
            </VStack>
          </Box>
        </MotionBox>

        <MotionBox
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ delay: 0.8, duration: 0.5 }}
        >
          <HStack spacing={4}>
            <Button
              variant="glow"
              size="lg"
              px={8}
              onClick={onNextRound}
            >
              Next Round
            </Button>
            <Button
              variant="ghost"
              size="lg"
              color="gray.400"
              onClick={onQuit}
            >
              Quit
            </Button>
          </HStack>
        </MotionBox>

        <MotionBox
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ delay: 1, duration: 0.5 }}
        >
          <Text color="gray.500" fontSize="sm">
            Difficulty increases each round - stars spawn faster!
          </Text>
        </MotionBox>
      </Flex>
    </Container>
  );
}

export default CelebrationScreen;
