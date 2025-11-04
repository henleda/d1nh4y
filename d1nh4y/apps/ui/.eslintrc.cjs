module.exports = {
  extends: ['../../config/eslint/.eslintrc.cjs'],
  parser: require.resolve('@typescript-eslint/parser'),
  parserOptions: {
    project: './tsconfig.json'
  }
};

