import React, { useEffect, useRef, useCallback } from 'react';
import {
  Box,
  Flex,
  HStack,
  VStack,
  Text,
  Progress,
  Badge,
  IconButton,
} from '@chakra-ui/react';
import { motion } from 'framer-motion';

const MotionBox = motion(Box);

function GameScreen({ gameState, config, onMovePlayer, onSetPosition, onQuit }) {
  const canvasRef = useRef(null);
  const keysPressed = useRef(new Set());

  // Handle keyboard input
  useEffect(() => {
    const handleKeyDown = (e) => {
      keysPressed.current.add(e.key.toLowerCase());

      // Player 1 controls (WASD)
      const p1Dirs = {
        w: { dx: 0, dy: -1 },
        s: { dx: 0, dy: 1 },
        a: { dx: -1, dy: 0 },
        d: { dx: 1, dy: 0 },
      };

      // Player 2 controls (Arrow keys)
      const p2Dirs = {
        arrowup: { dx: 0, dy: -1 },
        arrowdown: { dx: 0, dy: 1 },
        arrowleft: { dx: -1, dy: 0 },
        arrowright: { dx: 1, dy: 0 },
      };

      const key = e.key.toLowerCase();
      if (p1Dirs[key]) {
        onMovePlayer(1, p1Dirs[key]);
        e.preventDefault();
      }
      if (p2Dirs[key]) {
        onMovePlayer(2, p2Dirs[key]);
        e.preventDefault();
      }

      if (key === 'escape') {
        onQuit();
      }
    };

    const handleKeyUp = (e) => {
      keysPressed.current.delete(e.key.toLowerCase());
    };

    window.addEventListener('keydown', handleKeyDown);
    window.addEventListener('keyup', handleKeyUp);

    return () => {
      window.removeEventListener('keydown', handleKeyDown);
      window.removeEventListener('keyup', handleKeyUp);
    };
  }, [onMovePlayer, onQuit]);

  // Canvas rendering
  const draw = useCallback(() => {
    const canvas = canvasRef.current;
    if (!canvas || !gameState) return;

    const ctx = canvas.getContext('2d');
    const width = canvas.width;
    const height = canvas.height;

    // Scale factors
    const scaleX = width / config.viewport_width;
    const scaleY = height / config.viewport_height;

    // Clear canvas
    ctx.fillStyle = '#1a1a2e';
    ctx.fillRect(0, 0, width, height);

    // Draw home bases
    const baseWidth = config.home_base_width * scaleX;
    const baseHeight = config.home_base_height * scaleY;

    // Player 1 home base (left)
    ctx.fillStyle = 'rgba(0, 255, 0, 0.2)';
    ctx.fillRect(0, height - baseHeight, baseWidth, baseHeight);
    ctx.strokeStyle = '#00FF00';
    ctx.lineWidth = 2;
    ctx.strokeRect(0, height - baseHeight, baseWidth, baseHeight);

    // Player 2 home base (right)
    ctx.fillStyle = 'rgba(255, 0, 0, 0.2)';
    ctx.fillRect(width - baseWidth, height - baseHeight, baseWidth, baseHeight);
    ctx.strokeStyle = '#FF0000';
    ctx.lineWidth = 2;
    ctx.strokeRect(width - baseWidth, height - baseHeight, baseWidth, baseHeight);

    // Draw stars
    gameState.stars.forEach((star) => {
      const x = star.position.x * scaleX;
      const y = star.position.y * scaleY;
      const size = config.star_size * star.scale * scaleX;

      ctx.save();
      ctx.translate(x, y);

      // Draw star shape
      if (star.is_solid) {
        ctx.fillStyle = '#FFD700';
        drawStar(ctx, 0, 0, 5, size, size / 2);
        ctx.fill();
      } else {
        ctx.strokeStyle = '#FFFF00';
        ctx.lineWidth = 2;
        drawStar(ctx, 0, 0, 5, size, size / 2);
        ctx.stroke();
      }

      ctx.restore();
    });

    // Draw players
    gameState.players.forEach((player) => {
      const x = player.position.x * scaleX;
      const y = player.position.y * scaleY;
      const size = config.player_size * player.scale * scaleX;

      ctx.save();
      ctx.translate(x, y);
      ctx.rotate((player.rotation * Math.PI) / 180);

      // Player color
      ctx.fillStyle = player.id === 1 ? '#00FF00' : '#FF0000';

      // Draw rounded rectangle or square based on home base status
      if (player.corner_radius > 0) {
        roundRect(ctx, -size / 2, -size / 2, size, size, player.corner_radius);
        ctx.fill();
      } else {
        ctx.fillRect(-size / 2, -size / 2, size, size);
      }

      // Draw player number
      ctx.fillStyle = '#000';
      ctx.font = `${size * 0.5}px sans-serif`;
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      ctx.fillText(player.id.toString(), 0, 0);

      ctx.restore();
    });
  }, [gameState, config]);

  useEffect(() => {
    draw();
  }, [draw]);

  if (!gameState || !config) {
    return <Box>Loading...</Box>;
  }

  const player1 = gameState.players[0];
  const player2 = gameState.players[1];

  return (
    <Flex direction="column" h="100vh" bg="game.background">
      {/* Header */}
      <Flex
        justify="space-between"
        align="center"
        p={4}
        bg="game.surface"
        borderBottom="1px solid"
        borderColor="game.border"
      >
        {/* Player 1 Stats */}
        <HStack spacing={4}>
          <Badge colorScheme="green" fontSize="md" px={3} py={1}>
            Player 1
          </Badge>
          <VStack spacing={0} align="start">
            <Text color="green.400" fontWeight="bold" fontSize="xl">
              {player1.score} pts
            </Text>
            <HStack>
              <Text color="gray.400" fontSize="sm">
                Health:
              </Text>
              <Progress
                value={player1.base_health * 100}
                colorScheme={
                  player1.base_health > 0.6
                    ? 'green'
                    : player1.base_health > 0.3
                    ? 'yellow'
                    : 'red'
                }
                size="sm"
                w="100px"
                borderRadius="full"
              />
            </HStack>
          </VStack>
        </HStack>

        {/* Center Info */}
        <VStack spacing={0}>
          <Text color="accent.400" fontWeight="bold">
            Round {gameState.round}
          </Text>
          <Text color="gray.400" fontSize="sm">
            Stars: {gameState.stars_collected} / {gameState.stars_per_round}
          </Text>
        </VStack>

        {/* Player 2 Stats */}
        <HStack spacing={4}>
          <VStack spacing={0} align="end">
            <Text color="red.400" fontWeight="bold" fontSize="xl">
              {player2.score} pts
            </Text>
            <HStack>
              <Progress
                value={player2.base_health * 100}
                colorScheme={
                  player2.base_health > 0.6
                    ? 'green'
                    : player2.base_health > 0.3
                    ? 'yellow'
                    : 'red'
                }
                size="sm"
                w="100px"
                borderRadius="full"
              />
              <Text color="gray.400" fontSize="sm">
                Health
              </Text>
            </HStack>
          </VStack>
          <Badge colorScheme="red" fontSize="md" px={3} py={1}>
            Player 2
          </Badge>
        </HStack>
      </Flex>

      {/* Game Canvas */}
      <Box flex={1} position="relative" overflow="hidden">
        <canvas
          ref={canvasRef}
          width={config.viewport_width}
          height={config.viewport_height}
          style={{
            width: '100%',
            height: '100%',
            objectFit: 'contain',
          }}
        />
      </Box>

      {/* Footer */}
      <Box
        p={2}
        bg="game.surface"
        borderTop="1px solid"
        borderColor="game.border"
        textAlign="center"
      >
        <Text color="gray.500" fontSize="sm">
          P1: WASD | P2: Arrow Keys | ESC: Quit
        </Text>
      </Box>
    </Flex>
  );
}

// Helper function to draw a star shape
function drawStar(ctx, cx, cy, spikes, outerRadius, innerRadius) {
  let rot = (Math.PI / 2) * 3;
  let x = cx;
  let y = cy;
  const step = Math.PI / spikes;

  ctx.beginPath();
  ctx.moveTo(cx, cy - outerRadius);

  for (let i = 0; i < spikes; i++) {
    x = cx + Math.cos(rot) * outerRadius;
    y = cy + Math.sin(rot) * outerRadius;
    ctx.lineTo(x, y);
    rot += step;

    x = cx + Math.cos(rot) * innerRadius;
    y = cy + Math.sin(rot) * innerRadius;
    ctx.lineTo(x, y);
    rot += step;
  }

  ctx.lineTo(cx, cy - outerRadius);
  ctx.closePath();
}

// Helper function to draw rounded rectangle
function roundRect(ctx, x, y, width, height, radius) {
  ctx.beginPath();
  ctx.moveTo(x + radius, y);
  ctx.lineTo(x + width - radius, y);
  ctx.quadraticCurveTo(x + width, y, x + width, y + radius);
  ctx.lineTo(x + width, y + height - radius);
  ctx.quadraticCurveTo(x + width, y + height, x + width - radius, y + height);
  ctx.lineTo(x + radius, y + height);
  ctx.quadraticCurveTo(x, y + height, x, y + height - radius);
  ctx.lineTo(x, y + radius);
  ctx.quadraticCurveTo(x, y, x + radius, y);
  ctx.closePath();
}

export default GameScreen;
