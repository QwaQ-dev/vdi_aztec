// Roadmap catalog. "Live" means the feed is implemented in VDI; current telemetry
// is shown separately and must come from the Explorer API.
export const FEED_CATEGORIES = [
  { id: 'crypto_digital_assets', name: 'Crypto & Digital Assets', description: 'Digital asset spot prices quoted in USD.' },
  { id: 'traditional_financial_markets', name: 'Traditional Financial Markets', description: 'Stocks, ETFs, USD-related FX pairs and market sessions.' },
  { id: 'randomness_entropy', name: 'Randomness & Entropy', description: 'Publicly verifiable randomness sources.' },
  { id: 'real_world_data', name: 'Real-World Data', description: 'An open category shaped by concrete developer requirements.' },
];

const price = (id, name, category, status, description, subcategory) => ({
  id, name, category, status, valueType: 'decimal', unit: 'USD', description, subcategory,
});

export const FEED_CATALOG = [
  ...[
    ['BTC/USD', 'Bitcoin', 'live'], ['ETH/USD', 'Ethereum', 'live'],
    ['SOL/USD', 'Solana', 'planned'], ['BNB/USD', 'BNB', 'planned'],
    ['XRP/USD', 'XRP', 'planned'], ['ADA/USD', 'Cardano', 'planned'],
    ['DOGE/USD', 'Dogecoin', 'planned'], ['AVAX/USD', 'Avalanche', 'planned'],
    ['LINK/USD', 'Chainlink', 'planned'], ['DOT/USD', 'Polkadot', 'planned'],
    ['AZTEC/USD', 'AZTEC', 'planned'], ['ZEC/USD', 'Zcash', 'planned'],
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
    ['USD/JPY', 'US Dollar / Japanese Yen'], ['USD/CHF', 'US Dollar / Swiss Franc'],
    ['USD/CAD', 'US Dollar / Canadian Dollar'], ['USD/CNY', 'US Dollar / Chinese Yuan'],
    ['USD/KZT', 'US Dollar / Kazakhstani Tenge'],
  ].map(([id, name]) => ({
    id, name, category: 'traditional_financial_markets', subcategory: 'forex',
    status: 'planned', valueType: 'decimal', unit: 'quote currency per base currency',
    description: `Conventional Forex quotation: ${name}.`,
  })),
  ...[
    ['NYSE/MARKET_STATUS', 'NYSE Market Status'],
    ['NASDAQ/MARKET_STATUS', 'Nasdaq Market Status'],
    ['LSE/MARKET_STATUS', 'London Stock Exchange Market Status'],
    ['FOREX/MARKET_STATUS', 'Forex Market Status'],
  ].map(([id, name]) => ({
    id, name, category: 'traditional_financial_markets', subcategory: 'market_status',
    status: 'planned', valueType: 'enum', unit: null,
    description: 'Market session status. A missing price update is not evidence of a trading halt.',
    possibleValues: ['pre_market', 'open', 'post_market', 'closed', 'halted', 'unknown'],
  })),
  ...[
    ['DRAND/MAINNET', 'drand Mainnet'],
    ['DRAND/QUICKNET', 'drand Quicknet'],
  ].map(([id, name]) => ({
    id, name, category: 'randomness_entropy', status: 'planned',
    valueType: 'bytes', unit: null,
    description: 'Verifiable randomness beacon output with original proof and round metadata.',
  })),
];

export function categoryName(id) {
  return FEED_CATEGORIES.find((category) => category.id === id)?.name || id;
}
