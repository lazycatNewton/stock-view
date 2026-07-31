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
  MultiSelect,
  NavLink,
  Pagination,
  Paper,
  ScrollArea,
  Select,
  Stack,
  Switch,
  Table,
  Text,
  TextInput,
  Title,
  Tooltip
} from '@mantine/core';
import {
  IconAlertCircle,
  IconBuildingBank,
  IconEyeOff,
  IconLayoutSidebarLeftCollapse,
  IconLayoutSidebarLeftExpand,
  IconPencil,
  IconPlus,
  IconSearch,
  IconTable,
  IconTrash
} from '@tabler/icons-react';
import { useCallback, useEffect, useMemo, useState } from 'react';

import {
  createSector,
  createStock,
  deleteSector,
  deleteStock,
  listSectors,
  listStocks,
  updateSector,
  updateStock
} from './api/client';
import type { Market, SectorNode, SectorType, StockRow, StockStatus } from './types/domain';

interface StockFormState {
  id?: number;
  code: string;
  name: string;
  market: Market;
  status: StockStatus;
  hidden: boolean;
  sectorIds: string[];
}

interface SectorFormState {
  id?: number;
  name: string;
  type: SectorType;
}

type ActiveView = 'stocks' | 'sectors';
type PageSize = 20 | 50 | 100;

const emptyStockForm: StockFormState = {
  code: '',
  name: '',
  market: 'SH',
  status: 'active',
  hidden: false,
  sectorIds: []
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
  const [selectedSectorId, setSelectedSectorId] = useState<number | null>(null);
  const [activeView, setActiveView] = useState<ActiveView>('stocks');
  const [sidebarOpen, setSidebarOpen] = useState(true);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState<PageSize>(20);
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
          q: stockQuery || undefined,
          sector_id: selectedSectorId ?? undefined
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
  }, [page, pageSize, selectedSectorId, stockQuery]);

  useEffect(() => {
    void loadData();
  }, [loadData]);

  const sectorOptions = useMemo(
    () =>
      sectors.map((sector) => ({
        value: String(sector.id),
        label: sector.name
      })),
    [sectors]
  );

  const selectedSector = useMemo(
    () => sectors.find((sector) => sector.id === selectedSectorId) ?? null,
    [sectors, selectedSectorId]
  );

  const visibleStocks = stocks;

  const applyStockSearch = () => {
    const nextQuery = stockSearchInput.trim();
    if (nextQuery === stockQuery) {
      return;
    }
    setPage(1);
    setStockQuery(nextQuery);
  };

  const selectSectorFilter = (sectorId: number | null) => {
    setSelectedSectorId(sectorId);
    setPage(1);
  };

  const clearStockFilters = () => {
    setStockSearchInput('');
    setStockQuery('');
    selectSectorFilter(null);
  };

  const openSectorStocks = (sector: SectorNode) => {
    selectSectorFilter(sector.id);
    setActiveView('stocks');
  };

  const openCreateStock = () => {
    setStockForm(emptyStockForm);
    setStockModalOpen(true);
  };

  const openEditStock = (stock: StockRow) => {
    setStockForm({
      id: stock.id,
      code: stock.code,
      name: stock.name,
      market: stock.market,
      status: stock.status,
      hidden: stock.hidden,
      sectorIds: (stock.sectors ?? []).map((sector) => String(sector.id))
    });
    setStockModalOpen(true);
  };

  const openCreateSector = () => {
    setSectorForm(emptySectorForm);
    setSectorModalOpen(true);
  };

  const openEditSector = (sector: SectorNode) => {
    setSectorForm({
      id: sector.id,
      name: sector.name,
      type: sector.type
    });
    setSectorModalOpen(true);
  };

  const saveStock = async () => {
    setSaving(true);
    setError(null);
    try {
      const payload = {
        code: stockForm.code.trim(),
        name: stockForm.name.trim(),
        market: stockForm.market,
        status: stockForm.status,
        hidden: stockForm.hidden,
        sector_ids: stockForm.sectorIds.map(Number)
      };
      if (stockForm.id) {
        await updateStock(stockForm.id, payload);
      } else {
        await createStock(payload);
      }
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
      if (sectorForm.id) {
        await updateSector(sectorForm.id, payload);
      } else {
        await createSector(payload);
      }
      setSectorModalOpen(false);
      await loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : '保存板块失败');
    } finally {
      setSaving(false);
    }
  };

  const softDeleteStock = async (stock: StockRow) => {
    if (!window.confirm(`确定停用并隐藏 ${stock.code} ${stock.name} 吗？`)) {
      return;
    }
    setError(null);
    try {
      await deleteStock(stock.id);
      await loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : '停用股票失败');
    }
  };

  const removeSector = async (sector: SectorNode) => {
    if (!window.confirm(`确定删除板块 ${sector.name} 并移除相关股票标记吗？`)) {
      return;
    }
    setError(null);
    try {
      await deleteSector(sector.id);
      if (selectedSectorId === sector.id) {
        clearStockFilters();
      } else {
        await loadData();
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : '删除板块失败');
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
            label="板块树"
            leftSection={<IconBuildingBank size={18} />}
            onClick={() => setActiveView('sectors')}
          />
        </Stack>
      </AppShell.Navbar>

      <AppShell.Main>
        <Stack gap="md">
          <Group justify="space-between" align="flex-end">
            <Box>
              <Title order={2}>{activeView === 'stocks' ? '股票-板块关系管理' : '板块管理'}</Title>
              <Text size="sm" c="dimmed">
                {activeView === 'stocks' ? '维护A股基础信息、行业/概念板块和多板块归属。' : '维护全局唯一的行业和概念板块。'}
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
                  新增板块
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
                    {selectedSector && (
                      <Badge variant="light" color="red">
                        {selectedSector.name}
                      </Badge>
                    )}
                  </Group>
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
                    {(selectedSector || stockSearchInput) && (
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

                <Group mb="md" align="flex-end">
                  <Box className="sector-filter-panel">
                    <Text size="sm" fw={500} mb={4}>
                      板块筛选
                    </Text>
                    {sectors.length === 0 ? (
                      <Text size="sm" c="dimmed">
                        暂无板块
                      </Text>
                    ) : (
                      <Group gap="xs" align="flex-start" wrap="nowrap" className="sector-filter-scroll">
                        {sectors.map((sector) => (
                          <button
                            key={sector.id}
                            type="button"
                            className={
                              selectedSectorId === sector.id
                                ? 'sector-filter-link sector-filter-link-active'
                                : 'sector-filter-link'
                            }
                            onClick={() => selectSectorFilter(sector.id)}
                          >
                            {sector.name}
                          </button>
                        ))}
                      </Group>
                    )}
                  </Box>
                </Group>

                <Table striped highlightOnHover verticalSpacing="sm">
                  <Table.Thead>
                    <Table.Tr>
                      <Table.Th>代码</Table.Th>
                      <Table.Th>名称</Table.Th>
                      <Table.Th>市场</Table.Th>
                      <Table.Th>状态</Table.Th>
                      <Table.Th>板块</Table.Th>
                      <Table.Th>操作</Table.Th>
                    </Table.Tr>
                  </Table.Thead>
                  <Table.Tbody>
                    {visibleStocks.length === 0 ? (
                      <Table.Tr>
                        <Table.Td colSpan={6}>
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
                          <Table.Td>
                            <Badge color={stock.status === 'active' ? 'red' : 'gray'} variant="light">
                              {stock.status === 'active' ? '启用' : '停用'}
                            </Badge>
                          </Table.Td>
                          <Table.Td>
                            <Group gap={6}>
                              {sortStockSectors(stock.sectors ?? []).map((sector) => (
                                <Badge key={sector.id} color={sector.type === 'industry' ? 'blue' : 'red'} variant="light">
                                  {sector.name}
                                </Badge>
                              ))}
                              {stock.hidden && (
                                <Badge color="gray" variant="filled">
                                  隐藏
                                </Badge>
                              )}
                            </Group>
                          </Table.Td>
                          <Table.Td>
                            <Group gap={4}>
                              <Tooltip label="编辑">
                                <ActionIcon variant="subtle" aria-label="编辑" onClick={() => openEditStock(stock)}>
                                  <IconPencil size={16} />
                                </ActionIcon>
                              </Tooltip>
                              <Tooltip label="停用并隐藏">
                                <ActionIcon
                                  color="gray"
                                  variant="subtle"
                                  aria-label="停用并隐藏"
                                  onClick={() => void softDeleteStock(stock)}
                                >
                                  <IconEyeOff size={16} />
                                </ActionIcon>
                              </Tooltip>
                            </Group>
                          </Table.Td>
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
                    <Title order={4}>板块列表</Title>
                  </Group>
                  <ScrollArea h={560}>
                    <Table striped highlightOnHover verticalSpacing="sm">
                      <Table.Thead>
                        <Table.Tr>
                          <Table.Th>板块名称</Table.Th>
                          <Table.Th>分类</Table.Th>
                          <Table.Th>操作</Table.Th>
                        </Table.Tr>
                      </Table.Thead>
                      <Table.Tbody>
                        {sectors.length === 0 ? (
                          <Table.Tr>
                            <Table.Td colSpan={3}>
                              <Text size="sm" c="dimmed">
                                暂无板块
                              </Text>
                            </Table.Td>
                          </Table.Tr>
                        ) : (
                          sectors.map((sector) => (
                            <Table.Tr
                              key={sector.id}
                              className={
                                selectedSectorId === sector.id
                                  ? 'sector-table-row sector-table-row-selected'
                                  : 'sector-table-row'
                              }
                              onClick={() => openSectorStocks(sector)}
                            >
                              <Table.Td><Text size="sm" fw={600} className="sector-name">{sector.name}</Text></Table.Td>
                              <Table.Td>
                                <Badge size="sm" color={sector.type === 'industry' ? 'blue' : 'red'} variant="light">
                                  {sector.type === 'industry' ? '行业' : '概念'}
                                </Badge>
                              </Table.Td>
                              <Table.Td>
                                <Group gap={4}>
                                  <Tooltip label="编辑">
                                    <ActionIcon
                                      size="sm"
                                      variant="subtle"
                                      aria-label="编辑板块"
                                      onClick={(event) => {
                                        event.stopPropagation();
                                        openEditSector(sector);
                                      }}
                                    >
                                      <IconPencil size={14} />
                                    </ActionIcon>
                                  </Tooltip>
                                  <Tooltip label="删除">
                                    <ActionIcon
                                      size="sm"
                                      color="red"
                                      variant="subtle"
                                      aria-label="删除板块"
                                      onClick={(event) => {
                                        event.stopPropagation();
                                        void removeSector(sector);
                                      }}
                                    >
                                      <IconTrash size={14} />
                                    </ActionIcon>
                                  </Tooltip>
                                </Group>
                              </Table.Td>
                            </Table.Tr>
                          ))
                        )}
                      </Table.Tbody>
                    </Table>
                  </ScrollArea>
                </Paper>
              )}
            </Box>
          )}
        </Stack>
      </AppShell.Main>

      <Modal opened={stockModalOpen} onClose={() => setStockModalOpen(false)} title={stockForm.id ? '编辑股票' : '新增股票'}>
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
          <Select
            label="状态"
            value={stockForm.status}
            data={[
              { value: 'active', label: '启用' },
              { value: 'inactive', label: '停用' }
            ]}
            onChange={(value) => setStockForm({ ...stockForm, status: (value ?? 'active') as StockStatus })}
          />
          <MultiSelect
            label="所属板块"
            searchable
            clearable
            data={sectorOptions}
            value={stockForm.sectorIds}
            onChange={(value) => setStockForm({ ...stockForm, sectorIds: value })}
          />
          <Switch
            label="默认列表隐藏"
            checked={stockForm.hidden}
            onChange={(event) => setStockForm({ ...stockForm, hidden: event.currentTarget.checked })}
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

      <Modal opened={sectorModalOpen} onClose={() => setSectorModalOpen(false)} title={sectorForm.id ? '编辑板块' : '新增板块'}>
        <Stack>
          <TextInput
            label="板块名称"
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

function sortStockSectors(sectors: SectorNode[]): SectorNode[] {
  return [...sectors].sort((left, right) => {
    if (left.type !== right.type) {
      return left.type === 'industry' ? -1 : 1;
    }
    return left.id - right.id;
  });
}
