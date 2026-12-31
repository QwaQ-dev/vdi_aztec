export const FEED_CATEGORIES = [
  { id: 'crypto_digital_assets', name: 'Crypto & Digital Assets', description: 'Digital asset spot prices quoted in USD.' },
  { id: 'traditional_financial_markets', name: 'Traditional Financial Markets', description: 'Stocks, ETFs, foreign-currency prices quoted in USD, and market sessions.' },
  { id: 'randomness_entropy', name: 'Randomness & Entropy', description: 'Publicly verifiable randomness sources.' },
  { id: 'real_world_data', name: 'Real-World Data', description: 'Propose a new data source and describe how your application would use it.' },
];

const price = (id, name, category, status, description, subcategory) => ({
  id, name, category, status, valueType: 'decimal', unit: 'USD', description, subcategory,
});

export const FEED_CATALOG = [
  ...[
    ['BTC/USD', 'Bitcoin', 'implemented'], ['ETH/USD', 'Ethereum', 'implemented'],
    ['SOL/USD', 'Solana', 'implemented'], ['BNB/USD', 'BNB', 'implemented'],
    ['XRP/USD', 'XRP', 'implemented'], ['ADA/USD', 'Cardano', 'implemented'],
    ['DOGE/USD', 'Dogecoin', 'implemented'], ['AVAX/USD', 'Avalanche', 'implemented'],
    ['LINK/USD', 'Chainlink', 'implemented'], ['DOT/USD', 'Polkadot', 'implemented'],
    ['AZTEC/USD', 'AZTEC', 'implemented'], ['ZEC/USD', 'Zcash', 'implemented'],
  ].map(([id, name, status]) => price(
    id, name, 'crypto_digital_assets', status,
    `${name} spot price quoted in USD.`, 'crypto'
  )),
  ...[
    ['AAPL/USD', 'Apple', 'stocks'], ['MSFT/USD', 'Microsoft', 'stocks'],
    ['GOOGL/USD', 'Alphabet', 'stocks'], ['NVDA/USD', 'NVIDIA', 'stocks'],
    ['TSLA/USD', 'Tesla', 'stocks'], ['AMZN/USD', 'Amazon', 'stocks'],
    ['META/USD', 'Meta', 'stocks'],
    ['SPY/USD', 'SPDR S&P 500 ETF', 'etfs'], ['QQQ/USD', 'Invesco QQQ', 'etfs'],
    ['GLD/USD', 'SPDR Gold Shares', 'etfs'], ['TLT/USD', 'iShares 20+ Year Treasury Bond ETF', 'etfs'],
  ].map(([id, name, subcategory]) => price(
    id, name, 'traditional_financial_markets', 'planned',
    `${name} price quoted in USD.`, subcategory
  )),
  ...[
    ['EUR/USD', 'Euro / US Dollar'], ['GBP/USD', 'Pound Sterling / US Dollar'],
    ['AUD/USD', 'Australian Dollar / US Dollar'], ['NZD/USD', 'New Zealand Dollar / US Dollar'],
    ['JPY/USD', 'Japanese Yen / US Dollar'], ['CHF/USD', 'Swiss Franc / US Dollar'],
    ['CAD/USD', 'Canadian Dollar / US Dollar'], ['CNY/USD', 'Chinese Yuan / US Dollar'],
  ].map(([id, name]) => ({
    id, name, category: 'traditional_financial_markets', subcategory: 'forex',
    status: 'implemented', valueType: 'decimal', unit: 'USD per 1 unit of foreign currency',
    description: `USD value of one unit of ${name.split(" / ")[0]}.`,
  })),
  ...[
    ['NYSE/MARKET_STATUS', 'NYSE Market Status'],
    ['NASDAQ/MARKET_STATUS', 'Nasdaq Market Status'],
    ['LSE/MARKET_STATUS', 'London Stock Exchange Market Status'],
  ].map(([id, name]) => ({
    id, name, category: 'traditional_financial_markets', subcategory: 'market_status',
    status: 'implemented', valueType: 'enum', unit: null,
    description: 'Market session status. A missing price update is not evidence of a trading halt.',
    possibleValues: ['pre_market', 'open', 'post_market', 'closed', 'halted', 'unknown'],
  })),
  ...[
    ['DRAND/MAINNET', 'drand Mainnet'],
    ['DRAND/QUICKNET', 'drand Quicknet'],
  ].map(([id, name]) => ({
    id, name, category: 'randomness_entropy', status: 'implemented',
    valueType: 'object', unit: null,
    description: 'Beacon round, randomness, chain hash and signature metadata. Operators verify the BLS signature.',
  })),
];

export function categoryName(id) {
  return FEED_CATEGORIES.find((category) => category.id === id)?.name || id;
}
