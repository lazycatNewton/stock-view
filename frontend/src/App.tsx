import {
  ActionIcon,
  Alert,
  AppShell,
  Badge,
  Box,
  Button,
  Group,
  Loader,
  Modal,
  NavLink,
  Pagination,
  Paper,
  ScrollArea,
  Select,
  Stack,
  Table,
  Text,
  TextInput,
  Title,
  Tooltip
} from '@mantine/core';
import {
  IconAlertCircle,
  IconBuildingBank,
  IconLayoutSidebarLeftCollapse,
  IconLayoutSidebarLeftExpand,
  IconPlus,
  IconSearch,
  IconTable
} from '@tabler/icons-react';
import { useCallback, useEffect, useMemo, useState } from 'react';

import {
  createSector,
  createStock,
  listSectors,
  listStocks
} from './api/client';
import type { Market, SectorNode, SectorType, StockRow } from './types/domain';

interface StockFormState {
  code: string;
  name: string;
  market: Market;
}

interface SectorFormState {
  name: string;
  type: SectorType;
}

type ActiveView = 'stocks' | 'sectors';
type PageSize = 20 | 50 | 100;

const emptyStockForm: StockFormState = {
  code: '',
  name: '',
  market: 'SH'
};

const emptySectorForm: SectorFormState = {
  name: '',
  type: 'industry'
};

export function App() {
  const [stocks, setStocks] = useState<StockRow[]>([]);
  const [sectors, setSectors] = useState<SectorNode[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [stockModalOpen, setStockModalOpen] = useState(false);
  const [sectorModalOpen, setSectorModalOpen] = useState(false);
  const [stockForm, setStockForm] = useState<StockFormState>(emptyStockForm);
  const [sectorForm, setSectorForm] = useState<SectorFormState>(emptySectorForm);
  const [stockSearchInput, setStockSearchInput] = useState('');
  const [stockQuery, setStockQuery] = useState('');
  const [activeView, setActiveView] = useState<ActiveView>('stocks');
  const [sidebarOpen, setSidebarOpen] = useState(true);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState<PageSize>(20);
  const [sectorPage, setSectorPage] = useState(1);
  const [sectorPageSize, setSectorPageSize] = useState<PageSize>(20);
  const [stockTotal, setStockTotal] = useState(0);
  const [stockTotalPages, setStockTotalPages] = useState(0);

  const loadData = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [nextStocks, nextSectors] = await Promise.all([
        listStocks({
          page,
          page_size: pageSize,
          q: stockQuery || undefined
        }),
        listSectors()
      ]);
      setStocks(nextStocks.items ?? []);
      setStockTotal(nextStocks.total);
      setStockTotalPages(nextStocks.total_pages);
      setSectors(nextSectors);
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载数据失败');
    } finally {
      setLoading(false);
    }
  }, [page, pageSize, stockQuery]);

  useEffect(() => {
    void loadData();
  }, [loadData]);

  const visibleStocks = stocks;
  const sectorTotalPages = Math.max(Math.ceil(sectors.length / sectorPageSize), 1);
  const visibleSectors = useMemo(
    () => sectors.slice((sectorPage - 1) * sectorPageSize, sectorPage * sectorPageSize),
    [sectorPage, sectorPageSize, sectors]
  );

  useEffect(() => {
    setSectorPage((current) => Math.min(current, sectorTotalPages));
  }, [sectorTotalPages]);

  const applyStockSearch = () => {
    const nextQuery = stockSearchInput.trim();
    if (nextQuery === stockQuery) {
      return;
    }
    setPage(1);
    setStockQuery(nextQuery);
  };

  const clearStockFilters = () => {
    setStockSearchInput('');
    setStockQuery('');
  };

  const openCreateStock = () => {
    setStockForm(emptyStockForm);
    setStockModalOpen(true);
  };

  const openCreateSector = () => {
    setSectorForm(emptySectorForm);
    setSectorModalOpen(true);
  };

  const saveStock = async () => {
    setSaving(true);
    setError(null);
    try {
      const payload = {
        code: stockForm.code.trim(),
        name: stockForm.name.trim(),
        market: stockForm.market
      };
      await createStock(payload);
      setStockModalOpen(false);
      await loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : '保存股票失败');
    } finally {
      setSaving(false);
    }
  };

  const saveSector = async () => {
    setSaving(true);
    setError(null);
    try {
      const payload = {
        name: sectorForm.name.trim(),
        type: sectorForm.type
      };
      await createSector(payload);
      setSectorModalOpen(false);
      await loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : '保存行业或概念失败');
    } finally {
      setSaving(false);
    }
  };

  return (
    <AppShell
      header={{ height: 56 }}
      navbar={{ width: 248, breakpoint: 'sm', collapsed: { desktop: !sidebarOpen, mobile: !sidebarOpen } }}
      padding="md"
      transitionDuration={180}
      transitionTimingFunction="ease"
    >
      <AppShell.Header>
        <Group h="100%" px="md" justify="space-between">
          <Group gap="sm">
            <Tooltip label={sidebarOpen ? '隐藏侧边栏' : '显示侧边栏'}>
              <ActionIcon
                variant="default"
                onClick={() => setSidebarOpen((opened) => !opened)}
                aria-label={sidebarOpen ? '隐藏侧边栏' : '显示侧边栏'}
              >
                {sidebarOpen ? <IconLayoutSidebarLeftCollapse size={16} /> : <IconLayoutSidebarLeftExpand size={16} />}
              </ActionIcon>
            </Tooltip>
            <IconBuildingBank size={24} />
            <Title order={3}>stock-view</Title>
          </Group>
        </Group>
      </AppShell.Header>

      <AppShell.Navbar p="md">
        <Stack gap="xs">
          <NavLink
            active={activeView === 'stocks'}
            label="股票管理"
            leftSection={<IconTable size={18} />}
            onClick={() => setActiveView('stocks')}
          />
          <NavLink
            active={activeView === 'sectors'}
            label="行业或概念"
            leftSection={<IconBuildingBank size={18} />}
            onClick={() => setActiveView('sectors')}
          />
        </Stack>
      </AppShell.Navbar>

      <AppShell.Main>
        <Stack gap="md">
          <Group justify="space-between" align="flex-end">
            <Box>
              <Title order={2}>{activeView === 'stocks' ? '股票管理' : '行业或概念'}</Title>
              <Text size="sm" c="dimmed">
                {activeView === 'stocks' ? '维护A股基础信息。' : '维护全局唯一的行业和概念。'}
              </Text>
            </Box>
            <Group gap="xs">
              {activeView === 'stocks' && (
                <Button leftSection={<IconPlus size={16} />} onClick={openCreateStock}>
                  新增股票
                </Button>
              )}
              {activeView === 'sectors' && (
                <Button leftSection={<IconPlus size={16} />} onClick={openCreateSector}>
                  新增行业或概念
                </Button>
              )}
            </Group>
          </Group>

          {error && (
            <Alert color="red" icon={<IconAlertCircle size={16} />} withCloseButton onClose={() => setError(null)}>
              {error}
            </Alert>
          )}

          {loading ? (
            <Paper withBorder p="xl">
              <Group justify="center">
                <Loader size="sm" />
                <Text size="sm" c="dimmed">
                  正在加载数据
                </Text>
              </Group>
            </Paper>
          ) : (
            <Box className={activeView === 'sectors' ? 'sector-view-grid' : undefined}>
              {activeView === 'stocks' && (
                <Paper withBorder p="md" className="stock-table-panel">
                <Group justify="space-between" mb="md" className="stock-toolbar">
                  <Group gap="xs">
                    <TextInput
                      placeholder="输入代码或名称前缀"
                      leftSection={<IconSearch size={16} />}
                      value={stockSearchInput}
                      onChange={(event) => {
                        setStockSearchInput(event.currentTarget.value);
                      }}
                      onKeyDown={(event) => {
                        if (event.key === 'Enter') {
                          applyStockSearch();
                        }
                      }}
                    />
                    <Button variant="light" leftSection={<IconSearch size={16} />} onClick={applyStockSearch}>
                      搜索
                    </Button>
                    {stockSearchInput && (
                      <Button
                        variant="subtle"
                        size="xs"
                        onClick={clearStockFilters}
                      >
                        清空筛选
                      </Button>
                    )}
                    <Badge variant="outline">共 {stockTotal} 只股票</Badge>
                  </Group>
                </Group>

                <Table striped highlightOnHover verticalSpacing="sm">
                  <Table.Thead>
                    <Table.Tr>
                      <Table.Th>代码</Table.Th>
                      <Table.Th>名称</Table.Th>
                      <Table.Th>市场</Table.Th>
                    </Table.Tr>
                  </Table.Thead>
                  <Table.Tbody>
                    {visibleStocks.length === 0 ? (
                      <Table.Tr>
                        <Table.Td colSpan={3}>
                          <Text size="sm" c="dimmed">
                            暂无股票
                          </Text>
                        </Table.Td>
                      </Table.Tr>
                    ) : (
                      visibleStocks.map((stock) => (
                        <Table.Tr key={stock.id}>
                          <Table.Td fw={600}>{stock.code}</Table.Td>
                          <Table.Td>{stock.name}</Table.Td>
                          <Table.Td>{stock.market}</Table.Td>
                        </Table.Tr>
                      ))
                    )}
                  </Table.Tbody>
                </Table>
                <Group justify="space-between" mt="md">
                  <Group gap="xs">
                    <Text size="sm" c="dimmed">
                      每页
                    </Text>
                    <Select
                      size="xs"
                      w={88}
                      value={String(pageSize)}
                      data={[
                        { value: '20', label: '20' },
                        { value: '50', label: '50' },
                        { value: '100', label: '100' }
                      ]}
                      onChange={(value) => {
                        setPageSize(Number(value ?? '20') as PageSize);
                        setPage(1);
                      }}
                    />
                  </Group>
                  <Pagination
                    size="sm"
                    value={page}
                    total={Math.max(stockTotalPages, 1)}
                    onChange={setPage}
                  />
                </Group>
                </Paper>
              )}

              {activeView === 'sectors' && (
                <Paper withBorder p="md">
                  <Group justify="space-between" mb="sm">
                    <Title order={4}>行业或概念列表</Title>
                  </Group>
                  <ScrollArea h={560}>
                    <Table striped highlightOnHover verticalSpacing="sm">
                      <Table.Thead>
                        <Table.Tr>
                          <Table.Th>名称</Table.Th>
                          <Table.Th>分类</Table.Th>
                        </Table.Tr>
                      </Table.Thead>
                      <Table.Tbody>
                        {visibleSectors.length === 0 ? (
                          <Table.Tr>
                            <Table.Td colSpan={2}>
                              <Text size="sm" c="dimmed">
                                暂无行业或概念
                              </Text>
                            </Table.Td>
                          </Table.Tr>
                        ) : (
                          visibleSectors.map((sector) => (
                            <Table.Tr key={sector.id}>
                              <Table.Td><Text size="sm" fw={600} className="sector-name">{sector.name}</Text></Table.Td>
                              <Table.Td>
                                <Badge size="sm" color={sector.type === 'industry' ? 'blue' : 'red'} variant="light">
                                  {sector.type === 'industry' ? 'I' : 'N'}
                                </Badge>
                              </Table.Td>
                            </Table.Tr>
                          ))
                        )}
                      </Table.Tbody>
                    </Table>
                  </ScrollArea>
                  <Group justify="space-between" mt="md">
                    <Group gap="xs">
                      <Text size="sm" c="dimmed">
                        每页
                      </Text>
                      <Select
                        size="xs"
                        w={88}
                        value={String(sectorPageSize)}
                        data={[
                          { value: '20', label: '20' },
                          { value: '50', label: '50' },
                          { value: '100', label: '100' }
                        ]}
                        onChange={(value) => {
                          setSectorPageSize(Number(value ?? '20') as PageSize);
                          setSectorPage(1);
                        }}
                      />
                    </Group>
                    <Pagination
                      size="sm"
                      value={sectorPage}
                      total={sectorTotalPages}
                      onChange={setSectorPage}
                    />
                  </Group>
                </Paper>
              )}
            </Box>
          )}
        </Stack>
      </AppShell.Main>

      <Modal opened={stockModalOpen} onClose={() => setStockModalOpen(false)} title="新增股票">
        <Stack>
          <TextInput
            label="股票代码"
            placeholder="600519"
            value={stockForm.code}
            onChange={(event) => setStockForm({ ...stockForm, code: event.currentTarget.value })}
          />
          <TextInput
            label="股票名称"
            placeholder="贵州茅台"
            value={stockForm.name}
            onChange={(event) => setStockForm({ ...stockForm, name: event.currentTarget.value })}
          />
          <Select
            label="市场"
            value={stockForm.market}
            data={[
              { value: 'SH', label: 'SH' },
              { value: 'SZ', label: 'SZ' },
              { value: 'BJ', label: 'BJ' }
            ]}
            onChange={(value) => setStockForm({ ...stockForm, market: (value ?? 'SH') as Market })}
          />
          <Group justify="flex-end">
            <Button variant="default" onClick={() => setStockModalOpen(false)}>
              取消
            </Button>
            <Button loading={saving} onClick={() => void saveStock()}>
              保存
            </Button>
          </Group>
        </Stack>
      </Modal>

      <Modal opened={sectorModalOpen} onClose={() => setSectorModalOpen(false)} title="新增行业或概念">
        <Stack>
          <TextInput
            label="名称"
            placeholder="半导体"
            value={sectorForm.name}
            onChange={(event) => setSectorForm({ ...sectorForm, name: event.currentTarget.value })}
          />
          <Select
            label="分类"
            data={[
              { value: 'industry', label: '行业' },
              { value: 'notion', label: '概念' }
            ]}
            value={sectorForm.type}
            onChange={(value) => setSectorForm({ ...sectorForm, type: (value ?? 'industry') as SectorType })}
          />
          <Group justify="flex-end">
            <Button variant="default" onClick={() => setSectorModalOpen(false)}>
              取消
            </Button>
            <Button loading={saving} onClick={() => void saveSector()}>
              保存
            </Button>
          </Group>
        </Stack>
      </Modal>
    </AppShell>
  );
}
