import { beforeEach, describe, expect, it, vi } from 'vitest';

// requestPath 在 client 层（transport 管线），这里 mock 掉只验 resolver 契约
vi.mock('#/api/client', () => ({
  requestPath: vi.fn(),
}));

const { requestPath } = await import('#/api/client');
const { createBiResolvers } = await import('../bi-resolvers');

describe('bi-resolvers 通用取数', () => {
  beforeEach(() => {
    vi.mocked(requestPath).mockReset();
  });

  it('任意 dataset.id 都落到通用 resolver', async () => {
    vi.mocked(requestPath).mockResolvedValue({ items: [{ a: 1 }] });
    const resolvers = createBiResolvers();
    const rows = await resolvers['whatever-id']!({ id: 'whatever-id', name: 'x' } as any, {
      path: '/admin/v1/users',
    });
    expect(rows).toEqual([{ a: 1 }]);
    expect(requestPath).toHaveBeenCalledWith('/admin/v1/users', 'GET', undefined);
  });

  it('query 拼进查询串（值 String 化）', async () => {
    vi.mocked(requestPath).mockResolvedValue({ items: [] });
    const resolvers = createBiResolvers();
    await resolvers['ds1']!({ id: 'ds1', name: 'x' } as any, {
      path: '/admin/v1/users',
      query: { page: 2, pageSize: 50, enabled: true },
    });
    expect(requestPath).toHaveBeenCalledWith(
      '/admin/v1/users?page=2&pageSize=50&enabled=true',
      'GET',
      undefined,
    );
  });

  it('POST 带 body；query 照样拼串', async () => {
    vi.mocked(requestPath).mockResolvedValue({ items: [] });
    const resolvers = createBiResolvers();
    await resolvers['ds2']!({ id: 'ds2', name: 'x' } as any, {
      path: '/admin/v1/things:list',
      method: 'POST',
      query: { scope: 'all' },
      body: { kind: 'A' },
    });
    expect(requestPath).toHaveBeenCalledWith(
      '/admin/v1/things:list?scope=all',
      'POST',
      { kind: 'A' },
    );
  });

  it('itemsKey 指定响应行数组字段', async () => {
    vi.mocked(requestPath).mockResolvedValue({ data: [{ b: 2 }], total: 1 });
    const resolvers = createBiResolvers();
    const rows = await resolvers['ds3']!({ id: 'ds3', name: 'x' } as any, {
      path: '/admin/v1/custom',
      itemsKey: 'data',
    });
    expect(rows).toEqual([{ b: 2 }]);
  });

  it('缺 path 报错且信息带约定示例', async () => {
    const resolvers = createBiResolvers();
    await expect(
      resolvers['ds4']!({ id: 'ds4', name: 'x' } as any, {}),
    ).rejects.toThrow(/api\.params\.path/);
  });

  it('响应没有行数组报错且带实际键名', async () => {
    vi.mocked(requestPath).mockResolvedValue({ foo: 'bar' });
    const resolvers = createBiResolvers();
    await expect(
      resolvers['ds5']!({ id: 'ds5', name: 'x' } as any, { path: '/admin/v1/x' }),
    ).rejects.toThrow(/no array field "items".*foo/);
  });

  it('按 id 注册的专属 resolver 覆盖通用兜底', async () => {
    const specific = vi.fn(async () => [{ from: 'specific' }]);
    const resolvers = createBiResolvers({ special: specific });
    const rows = await resolvers['special']!({ id: 'special', name: 'x' } as any, undefined);
    expect(rows).toEqual([{ from: 'specific' }]);
    expect(requestPath).not.toHaveBeenCalled();
    // 其余 id 仍走通用
    vi.mocked(requestPath).mockResolvedValue({ items: [] });
    await resolvers['other']!({ id: 'other', name: 'x' } as any, { path: '/x' });
    expect(requestPath).toHaveBeenCalled();
  });
});
