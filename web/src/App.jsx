import React, { useState, useEffect, useCallback, useRef } from 'react';
import { Box, VStack, useToast } from '@chakra-ui/react';
import api from './api';
import WelcomeScreen from './components/WelcomeScreen';
import GameScreen from './components/GameScreen';
import GameOverScreen from './components/GameOverScreen';
import CelebrationScreen from './components/CelebrationScreen';

const SCREENS = {
  LOADING: 'loading',
  MENU: 'menu',
  PLAYING: 'playing',
  CELEBRATION: 'celebration',
  GAME_OVER: 'game_over',
};

function App() {
  const [screen, setScreen] = useState(SCREENS.LOADING);
  const [gameState, setGameState] = useState(null);
  const [config, setConfig] = useState(null);
  const [error, setError] = useState(null);
  const gameLoopRef = useRef(null);
  const lastUpdateRef = useRef(Date.now());
  const toast = useToast();

  // Initialize session
  useEffect(() => {
    const init = async () => {
      try {
        await api.createSession();
        const configRes = await api.getConfig();
        setConfig(configRes.config);
        setScreen(SCREENS.MENU);
      } catch (err) {
        setError(err.message);
        toast({
          title: 'Connection Error',
          description: 'Could not connect to game server. Make sure the backend is running.',
          status: 'error',
          duration: null,
          isClosable: true,
        });
      }
    };

    init();

    return () => {
      api.deleteSession();
      if (gameLoopRef.current) {
        cancelAnimationFrame(gameLoopRef.current);
      }
    };
  }, [toast]);

  // Game loop
  const gameLoop = useCallback(async () => {
    if (screen !== SCREENS.PLAYING) return;

    const now = Date.now();
    const dt = (now - lastUpdateRef.current) / 1000;
    lastUpdateRef.current = now;

    try {
      const result = await api.update(dt);
      const state = result.state;
      setGameState(state);

      // Check for screen transitions
      if (state.state === 'celebration') {
        setScreen(SCREENS.CELEBRATION);
      } else if (state.state === 'game_over') {
        setScreen(SCREENS.GAME_OVER);
      }
    } catch (err) {
      console.error('Game loop error:', err);
    }

    gameLoopRef.current = requestAnimationFrame(gameLoop);
  }, [screen]);

  // Start/stop game loop based on screen
  useEffect(() => {
    if (screen === SCREENS.PLAYING) {
      lastUpdateRef.current = Date.now();
      gameLoopRef.current = requestAnimationFrame(gameLoop);
    } else {
      if (gameLoopRef.current) {
        cancelAnimationFrame(gameLoopRef.current);
      }
    }

    return () => {
      if (gameLoopRef.current) {
        cancelAnimationFrame(gameLoopRef.current);
      }
    };
  }, [screen, gameLoop]);

  const handleStartGame = async () => {
    try {
      const result = await api.startGame();
      setGameState(result.state);
      setScreen(SCREENS.PLAYING);
    } catch (err) {
      toast({
        title: 'Error',
        description: err.message,
        status: 'error',
        duration: 5000,
      });
    }
  };

  const handleNextRound = async () => {
    try {
      const result = await api.startRound();
      setGameState(result.state);
      setScreen(SCREENS.PLAYING);
    } catch (err) {
      toast({
        title: 'Error',
        description: err.message,
        status: 'error',
        duration: 5000,
      });
    }
  };

  const handleReturnToMenu = async () => {
    try {
      await api.resetGame();
      setGameState(null);
      setScreen(SCREENS.MENU);
    } catch (err) {
      toast({
        title: 'Error',
        description: err.message,
        status: 'error',
        duration: 5000,
      });
    }
  };

  const handleMovePlayer = async (playerId, direction) => {
    try {
      await api.movePlayer(playerId, direction);
    } catch (err) {
      console.error('Move error:', err);
    }
  };

  const handleSetPosition = async (playerId, position) => {
    try {
      await api.setPlayerPosition(playerId, position);
    } catch (err) {
      console.error('Position error:', err);
    }
  };

  if (error && screen === SCREENS.LOADING) {
    return (
      <Box
        minH="100vh"
        bg="game.background"
        display="flex"
        alignItems="center"
        justifyContent="center"
        p={4}
      >
        <VStack spacing={4}>
          <Box color="red.500" fontSize="xl">
            {error}
          </Box>
          <Box color="gray.400">
            Make sure the backend server is running on port 8765
          </Box>
        </VStack>
      </Box>
    );
  }

  return (
    <Box minH="100vh" bg="game.background">
      {screen === SCREENS.LOADING && (
        <Box
          minH="100vh"
          display="flex"
          alignItems="center"
          justifyContent="center"
        >
          <Box color="brand.500" fontSize="2xl">
            Loading...
          </Box>
        </Box>
      )}

      {screen === SCREENS.MENU && (
        <WelcomeScreen onStartGame={handleStartGame} />
      )}

      {screen === SCREENS.PLAYING && gameState && config && (
        <GameScreen
          gameState={gameState}
          config={config}
          onMovePlayer={handleMovePlayer}
          onSetPosition={handleSetPosition}
          onQuit={handleReturnToMenu}
        />
      )}

      {screen === SCREENS.CELEBRATION && gameState && (
        <CelebrationScreen
          gameState={gameState}
          onNextRound={handleNextRound}
          onQuit={handleReturnToMenu}
        />
      )}

      {screen === SCREENS.GAME_OVER && gameState && (
        <GameOverScreen
          gameState={gameState}
          onReturnToMenu={handleReturnToMenu}
        />
      )}
    </Box>
  );
}

export default App;
