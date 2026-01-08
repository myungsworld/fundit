'use client';

import Link from 'next/link';
import { useAccount, useConnect, useDisconnect, useChainId } from 'wagmi';
import { injected } from 'wagmi/connectors';

export function Header() {
  const { address, isConnected } = useAccount();
  const { connect, isPending } = useConnect();
  const { disconnect } = useDisconnect();
  const chainId = useChainId();

  const getNetworkName = (id: number) => {
    switch (id) {
      case 1:
        return 'Mainnet';
      case 11155111:
        return 'Sepolia';
      case 31337:
        return 'Local';
      default:
        return `Chain ${id}`;
    }
  };

  const formatAddress = (addr: string) => {
    return `${addr.slice(0, 6)}...${addr.slice(-4)}`;
  };

  return (
    <header className="bg-white shadow-sm border-b">
      <div className="container mx-auto px-4">
        <div className="flex items-center justify-between h-16">
          <div className="flex items-center gap-8">
            <Link href="/" className="text-xl font-bold text-blue-600">
              Fundit
            </Link>
            <nav className="hidden md:flex items-center gap-6">
              <Link href="/campaigns" className="text-gray-600 hover:text-gray-900">
                캠페인
              </Link>
              <Link href="/campaigns/create" className="text-gray-600 hover:text-gray-900">
                캠페인 만들기
              </Link>
              {isConnected && (
                <Link href="/my" className="text-gray-600 hover:text-gray-900">
                  내 활동
                </Link>
              )}
            </nav>
          </div>

          <div className="flex items-center gap-4">
            {isConnected && (
              <span className="text-sm text-gray-500 hidden sm:inline">
                {getNetworkName(chainId)}
              </span>
            )}

            {isConnected ? (
              <div className="flex items-center gap-3">
                <span className="text-sm font-medium text-gray-700">
                  {formatAddress(address!)}
                </span>
                <button
                  onClick={() => disconnect()}
                  className="px-4 py-2 text-sm text-gray-600 border border-gray-300 rounded-lg hover:bg-gray-50"
                >
                  연결 해제
                </button>
              </div>
            ) : (
              <button
                onClick={() => connect({ connector: injected() })}
                disabled={isPending}
                className="px-4 py-2 text-sm text-white bg-blue-600 rounded-lg hover:bg-blue-700 disabled:opacity-50"
              >
                {isPending ? '연결 중...' : '지갑 연결'}
              </button>
            )}
          </div>
        </div>
      </div>
    </header>
  );
}
