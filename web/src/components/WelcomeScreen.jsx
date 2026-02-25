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
} from '@chakra-ui/react';
import { motion } from 'framer-motion';

const MotionBox = motion(Box);
const MotionHeading = motion(Heading);

function WelcomeScreen({ onStartGame }) {
  return (
    <Container maxW="container.lg" h="100vh" centerContent>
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
            size="3xl"
            bgGradient="linear(to-r, brand.400, accent.400)"
            bgClip="text"
            initial={{ opacity: 0, y: -50 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.8, ease: 'easeOut' }}
          >
            LITTLE BOXES
          </MotionHeading>

          <MotionBox
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            transition={{ delay: 0.3, duration: 0.5 }}
          >
            <Text color="gray.400" fontSize="lg" textAlign="center">
              A star-collecting game for two players
            </Text>
          </MotionBox>
        </VStack>

        <MotionBox
          initial={{ opacity: 0, scale: 0.8 }}
          animate={{ opacity: 1, scale: 1 }}
          transition={{ delay: 0.5, duration: 0.5 }}
        >
          <Button
            variant="glow"
            size="lg"
            px={12}
            py={6}
            fontSize="xl"
            onClick={onStartGame}
          >
            Start Game
          </Button>
        </MotionBox>

        <MotionBox
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ delay: 0.8, duration: 0.5 }}
          w="100%"
          maxW="500px"
        >
          <Box
            bg="game.surface"
            p={6}
            borderRadius="lg"
            border="1px solid"
            borderColor="game.border"
          >
            <VStack spacing={4} align="stretch">
              <Heading size="sm" color="accent.400">
                How to Play
              </Heading>

              <Flex justify="space-between" gap={8}>
                <VStack align="start" flex={1}>
                  <Badge colorScheme="green">Player 1</Badge>
                  <Text color="gray.300" fontSize="sm">
                    W - Move Up
                  </Text>
                  <Text color="gray.300" fontSize="sm">
                    S - Move Down
                  </Text>
                  <Text color="gray.300" fontSize="sm">
                    A - Move Left
                  </Text>
                  <Text color="gray.300" fontSize="sm">
                    D - Move Right
                  </Text>
                </VStack>

                <VStack align="start" flex={1}>
                  <Badge colorScheme="red">Player 2</Badge>
                  <Text color="gray.300" fontSize="sm">
                    ↑ - Move Up
                  </Text>
                  <Text color="gray.300" fontSize="sm">
                    ↓ - Move Down
                  </Text>
                  <Text color="gray.300" fontSize="sm">
                    ← - Move Left
                  </Text>
                  <Text color="gray.300" fontSize="sm">
                    → - Move Right
                  </Text>
                </VStack>
              </Flex>

              <Box pt={2} borderTop="1px solid" borderColor="game.border">
                <Text color="gray.400" fontSize="sm">
                  Collect falling stars to score points! Stay off your home base
                  to collect stars, but watch your health bar - it depletes when
                  you're away. Stars that hit the ground explode and damage nearby
                  players!
                </Text>
              </Box>
            </VStack>
          </Box>
        </MotionBox>
      </Flex>
    </Container>
  );
}

export default WelcomeScreen;
