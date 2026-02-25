import { extendTheme } from '@chakra-ui/react';

const theme = extendTheme({
  config: {
    initialColorMode: 'dark',
    useSystemColorMode: false,
  },
  colors: {
    brand: {
      50: '#fff8e6',
      100: '#ffeab3',
      200: '#ffdc80',
      300: '#ffce4d',
      400: '#ffc01a',
      500: '#D4922A', // Primary orange
      600: '#b37a23',
      700: '#8c5f1c',
      800: '#664515',
      900: '#402b0e',
    },
    accent: {
      50: '#e6f4f7',
      100: '#b3dde6',
      200: '#80c6d5',
      300: '#4dafc4',
      400: '#1a98b3',
      500: '#4A90A4', // Primary blue
      600: '#3e7889',
      700: '#325f6e',
      800: '#264753',
      900: '#1a2f38',
    },
    player1: {
      500: '#00FF00', // Green
      600: '#00CC00',
    },
    player2: {
      500: '#FF0000', // Red
      600: '#CC0000',
    },
    star: {
      500: '#FFD700', // Gold
      600: '#FFA500', // Orange for solid
    },
    game: {
      background: '#1a1a2e',
      surface: '#16213e',
      border: '#0f3460',
    },
  },
  styles: {
    global: {
      body: {
        bg: 'game.background',
        color: 'white',
      },
    },
  },
  components: {
    Button: {
      variants: {
        game: {
          bg: 'brand.500',
          color: 'white',
          _hover: {
            bg: 'brand.600',
            transform: 'scale(1.05)',
          },
          _active: {
            bg: 'brand.700',
          },
          transition: 'all 0.2s',
        },
        glow: {
          bg: 'accent.500',
          color: 'white',
          boxShadow: '0 0 20px rgba(74, 144, 164, 0.5)',
          _hover: {
            bg: 'accent.600',
            boxShadow: '0 0 30px rgba(74, 144, 164, 0.7)',
          },
        },
      },
    },
  },
});

export default theme;
