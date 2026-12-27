import { useEffect, useRef, useState } from 'react';
import {
  DrawerForm,
  ModalForm,
  ProFormSwitch,
  ProFormText,
  ProFormTextArea,
} from '@ant-design/pro-components';
import type { ActionType, ProColumns } from '@ant-design/pro-components';
import { ListTable, PaginationQuery, TABLE } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import JsonHighlight from '@/components/common/JsonHighlight';
import { Alert, App, Button, Form, Tag, Typography } from 'antd';
import { DeleteOutlined, EditOutlined, EyeOutlined, PlusOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type {
  notificationservicev1_CreateNotificationTemplateRequest,
  notificationservicev1_NotificationTemplate as NotificationTemplate,
  notificationservicev1_RenderNotificationTemplateRequest,
  notificationservicev1_UpdateNotificationTemplateRequest,
} from '@/api/generated/admin/service/v1';
import {
  fetchListNotificationTemplates,
  useCreateNotificationTemplate,
  useDeleteNotificationTemplate,
  useRenderNotificationTemplate,
  useUpdateNotificationTemplate,
} from '@/api/hooks/notification-template';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

type RenderResult = { title: string; content: string };

/** 从标题+正文模板中提取去重后的 {{var}} 变量名 */
function extractTemplateVars(...texts: (string | undefined)[]): string[] {
  const seen = new Set<string>();
  const vars: string[] = [];
  for (const text of texts) {
    if (!text) continue;
    const matches = text.matchAll(/\{\{\s*([^}\s]+)\s*\}\}/g);
    for (const m of matches) {
      const name = m[1];
      if (name && !seen.has(name)) {
        seen.add(name);
        vars.push(name);
      }
    }
  }
  return vars;
}

/** 零 XSS 模板变量高亮：把 {{var}} 渲染成蓝色等宽小 pill */
function renderTemplateVars(text?: string) {
  if (!text) return <span className="text-slate-400">-</span>;
  const parts = text.split(/(\{\{[^}]+\}\})/g);
  return (
    <span className="block truncate text-xs" title={text}>
      {parts.map((part, idx) =>
        part.startsWith('{{') && part.endsWith('}}') ? (
          <span
            key={idx}
            className="mx-0.5 inline-block rounded bg-blue-500/15 px-1 py-0 font-mono text-[11px] leading-[18px] text-blue-600 dark:text-blue-300"
          >
            {part}
          </span>
        ) : (
          <span key={idx}>{part}</span>
        ),
      )}
    </span>
  );
}

const NotificationTemplatePage = () => {
  const { t } = useTranslation('notification-template');
  const actionRef = useRef<ActionType>(null);
  const { message } = App.useApp();

  const [formOpen, setFormOpen] = useState(false);
  const [drawerForm] = Form.useForm();
  const [renderForm] = Form.useForm();
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(formOpen, () =>
    setFormOpen(false),
  );
  const [formMode, setFormMode] = useState<'create' | 'edit'>('create');
  const [selected, setSelected] = useState<NotificationTemplate | undefined>();
  const [renderTarget, setRenderTarget] = useState<NotificationTemplate | undefined>();
  const [renderResult, setRenderResult] = useState<RenderResult | undefined>();
  const watchedVarsJson = Form.useWatch('varsJson', renderForm) as string | undefined;

  useEffect(() => {
    if (!renderTarget) return;
    const vars = extractTemplateVars(renderTarget.titleTemplate, renderTarget.contentTemplate);
    const skeleton = vars.length
      ? JSON.stringify(Object.fromEntries(vars.map((k) => [k, ''])), null, 2)
      : '{}';
    renderForm.setFieldsValue({ varsJson: skeleton });
  }, [renderTarget, renderForm]);

  useEffect(() => {
    if (!formOpen) return;
    drawerForm.resetFields();
    if (formMode === 'create') {
      drawerForm.setFieldsValue({ isEnabled: true });
    } else if (selected) {
      drawerForm.setFieldsValue({ ...selected });
    }
  }, [formOpen, formMode, selected, drawerForm]);

  const refresh = () => actionRef.current?.reload();

  const createMutation = useCreateNotificationTemplate();
  const updateMutation = useUpdateNotificationTemplate();
  const deleteMutation = useDeleteNotificationTemplate();
  const renderMutation = useRenderNotificationTemplate();

  const handleDelete = async (record: NotificationTemplate) => {
    if (!record.id) return;
    try {
      await deleteMutation.mutateAsync({ id: record.id });
      message.success(t('deleteSuccess'));
      refresh();
    } catch (error: any) {
      console.error('delete notification template failed', error);
      message.error(error.message || t('deleteFailed'));
    }
  };

  const handleSubmit = async (values: Record<string, any>) => {
    const data = {
      name: values.name,
      code: values.code,
      titleTemplate: values.titleTemplate,
      contentTemplate: values.contentTemplate,
      isEnabled: !!values.isEnabled,
      remark: values.remark,
    };
    try {
      if (formMode === 'create') {
        const req: notificationservicev1_CreateNotificationTemplateRequest = { data };
        await createMutation.mutateAsync(req);
        message.success(t('createSuccess'));
      } else if (selected?.id) {
        const req: notificationservicev1_UpdateNotificationTemplateRequest = {
          id: selected.id,
          data,
          updateMask: 'name,titleTemplate,contentTemplate,isEnabled,remark',
        };
        await updateMutation.mutateAsync(req);
        message.success(t('updateSuccess'));
      }
      setFormOpen(false);
      refresh();
      return true;
    } catch (error: any) {
      console.error('save notification template failed', error);
      message.error(error.message || t('saveFailed'));
      return false;
    }
  };

  const handleRender = async (values: { varsJson?: string }) => {
    if (!renderTarget?.id) return false;
    let variables: Record<string, string> = {};
    const raw = (values.varsJson || '').trim();
    if (raw) {
      try {
        variables = JSON.parse(raw);
      } catch (error: any) {
        console.error('parse template vars json failed', error);
        message.error(t('varsJsonInvalid'));
        return false;
      }
    }
    try {
      const req: notificationservicev1_RenderNotificationTemplateRequest = {
        id: renderTarget.id,
        variables,
      };
      const resp = await renderMutation.mutateAsync(req);
      setRenderResult({ title: resp.title ?? '', content: resp.content ?? '' });
      return false;
    } catch (error: any) {
      console.error('render notification template failed', error);
      message.error(error.message || t('renderFailed'));
      return false;
    }
  };

  const columns: ProColumns<NotificationTemplate>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 170,
      ellipsis: true,
    },
    {
      title: t('code'),
      dataIndex: 'code',
      width: 190,
      render: (_, record) =>
        record.code ? (
          <Typography.Text
            copyable={{ text: record.code }}
            className="inline-flex max-w-[165px] items-center rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:text-slate-200"
          >
            {record.code}
          </Typography.Text>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('titleTemplate'),
      dataIndex: 'titleTemplate',
      width: 240,
      ellipsis: true,
      fieldProps: { allowClear: true },
      render: (_, record) => renderTemplateVars(record.titleTemplate),
    },
    {
      title: t('contentTemplate'),
      dataIndex: 'contentTemplate',
      ellipsis: true,
      hideInSearch: true,
      render: (_, record) => renderTemplateVars(record.contentTemplate),
    },
    {
      title: t('isEnabled'),
      dataIndex: 'isEnabled',
      width: 90,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        options: [
          { label: t('enabledOn'), value: true },
          { label: t('enabledOff'), value: false },
        ],
      },
      render: (_, record) =>
        record.isEnabled ? (
          <Tag color="success" className="m-0">
            {t('enabledOn')}
          </Tag>
        ) : (
          <Tag className="m-0">{t('enabledOff')}</Tag>
        ),
    },
    {
      title: t('updatedAt'),
      dataIndex: 'updatedAt',
      width: 168,
      valueType: 'dateTime',
      hideInSearch: true,
      render: (_, record) =>
        record.updatedAt ? (
          <span className="font-mono text-xs tabular-nums">{record.updatedAt}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('actions'),
      valueType: 'option',
      width: 250,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'edit',
              label: t('shortEdit'),
              icon: <EditOutlined />,
              onClick: () => {
                setFormMode('edit');
                setSelected(record);
                setFormOpen(true);
              },
            },
            {
              key: 'render',
              label: t('render'),
              icon: <EyeOutlined />,
              onClick: () => {
                setRenderTarget(record);
                setRenderResult(undefined);
              },
            },
            {
              key: 'delete',
              label: t('delete'),
              icon: <DeleteOutlined />,
              danger: true,
              confirm: { title: t('deleteConfirm') },
              onClick: () => handleDelete(record),
            },
          ]}
        />
      ),
    },
  ];

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <div className="page-container-content flex flex-col">
        <ListTable<NotificationTemplate>
          actionRef={actionRef}
          columns={columns}
          request={async (params) => {
            const query = new PaginationQuery({
              paging: { page: params.current || 1, pageSize: params.pageSize || 20 },
              formValues: Object.fromEntries(
                Object.entries(params).filter(([key]) => !['current', 'pageSize'].includes(key)),
              ),
            });
            const response = await fetchListNotificationTemplates(query);
            return { data: response.items || [], total: Number(response.total ?? 0), success: true };
          }}
          rowKey="id"
          search={{
            optionRender: searchOptionRender,
            labelWidth: 'auto',
            defaultCollapsed: false,
            collapseRender: false,
          }}
          pagination={{
            defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
            showSizeChanger: true,
          }}
          options={{
            density: true,
            fullScreen: true,
            setting: { settingIcon: <ColumnSlidersIcon /> },
            reload: true,
          }}
          toolBarRender={() => [
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setFormMode('create');
                setSelected(undefined);
                setFormOpen(true);
              }}
            >
              {t('common:button.add')}
            </Button>,
          ]}
          size="middle"
          bordered
        />
      </div>

      <DrawerForm
        form={drawerForm}
        title={
          formMode === 'create'
            ? t('common:modal.create', { moduleName: t('moduleName') })
            : t('common:modal.update', { moduleName: t('moduleName') })
        }
        open={formOpen}
        onOpenChange={(v) => {
          if (v) setFormOpen(true);
        }}
        onValuesChange={handleValuesChange}
        drawerProps={{ destroyOnHidden: true, size: 680, onClose: guardClose }}
        submitTimeout={3000}
        onFinish={handleSubmit}
        layout="vertical"
      >
        <Alert
          type="info"
          showIcon
          title={
            <span className="text-xs font-medium">{t('txCodeHintTitle')}</span>
          }
          description={<span className="text-xs leading-relaxed opacity-85">{t('txCodeHint')}</span>}
          className="mb-3 py-2"
        />

        <div className="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
            {t('sectionBasic')}
          </div>
          <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ProFormText
              name="name"
              label={t('name')}
              rules={[
                { required: true, message: t('requiredName') },
                { max: 100, message: t('maxChars', { max: 100 }) },
              ]}
            />
            <ProFormText
              name="code"
              label={t('code')}
              tooltip={t('codeHint')}
              disabled={formMode === 'edit'}
              fieldProps={{ className: 'font-mono' }}
              rules={[
                { required: true, message: t('requiredCode') },
                { pattern: /^[A-Za-z0-9_-]{1,64}$/, message: t('codePattern') },
              ]}
            />
          </div>
        </div>

        <div className="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
            {t('sectionContent')}
          </div>
          <ProFormText
            name="titleTemplate"
            label={t('titleTemplate')}
            placeholder={t('titleTemplatePlaceholder')}
            rules={[
              { required: true, message: t('requiredTitleTemplate') },
              { max: 500, message: t('maxChars', { max: 500 }) },
            ]}
          />
          <ProFormTextArea
            name="contentTemplate"
            label={t('contentTemplate')}
            placeholder={t('contentTemplatePlaceholder')}
            rules={[
              { required: true, message: t('requiredContentTemplate') },
              { max: 20000, message: t('maxChars', { max: 20000 }) },
            ]}
            fieldProps={{
              autoSize: { minRows: 5, maxRows: 12 },
              maxLength: 20000,
              showCount: true,
              style: { resize: 'none' },
            }}
          />
        </div>

        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
            {t('sectionStatus')}
          </div>
          <ProFormSwitch name="isEnabled" label={t('isEnabled')} />
          <ProFormTextArea
            name="remark"
            label={t('remark')}
            fieldProps={{ autoSize: { minRows: 2, maxRows: 4 }, style: { resize: 'none' } }}
          />
        </div>
      </DrawerForm>

      <ModalForm<{ varsJson?: string }>
        form={renderForm}
        title={t('renderTitle', { name: renderTarget?.name || '' })}
        width={580}
        layout="vertical"
        open={!!renderTarget}
        onOpenChange={(open) => {
          if (!open) setRenderTarget(undefined);
        }}
        modalProps={{ destroyOnHidden: true }}
        submitter={{ searchConfig: { submitText: t('renderSubmit') } }}
        submitTimeout={10000}
        onFinish={handleRender}
      >
        {(() => {
          const vars = renderTarget
            ? extractTemplateVars(renderTarget.titleTemplate, renderTarget.contentTemplate)
            : [];
          return vars.length > 0 ? (
            <div className="mb-3 flex flex-wrap items-center gap-1.5">
              {vars.map((v) => (
                <span
                  key={v}
                  className="rounded bg-blue-500/15 px-1.5 py-0.5 font-mono text-[11px] text-blue-600 dark:text-blue-300"
                >
                  {`{{${v}}}`}
                </span>
              ))}
            </div>
          ) : null;
        })()}
        <ProFormTextArea
          name="varsJson"
          label={t('varsJson')}
          placeholder={t('varsJsonPlaceholder')}
          fieldProps={{
            autoSize: { minRows: 4, maxRows: 10 },
            className: 'font-mono text-xs',
            style: { resize: 'none' },
          }}
          extra={<span className="text-xs">{t('varsJsonHint')}</span>}
        />
        {watchedVarsJson?.trim() ? (
          <div className="mb-2 rounded-lg border border-slate-200 bg-slate-50/70 p-2.5 dark:border-[#243247] dark:bg-[#0f172a]/70">
            <JsonHighlight
              value={watchedVarsJson}
              className="m-0 max-h-40 overflow-auto whitespace-pre-wrap break-all font-mono text-xs leading-relaxed"
            />
          </div>
        ) : null}
        {renderResult && (
          <div className="mt-3 rounded-lg border border-slate-200 bg-slate-50/70 p-3 dark:border-[#243247] dark:bg-[#0f172a]/55">
            <div className="mb-2">
              <div className="mb-0.5 text-xs text-slate-500 dark:text-slate-400">
                {t('renderedTitle')}
              </div>
              <div className="text-sm font-medium">{renderResult.title}</div>
            </div>
            <div>
              <div className="mb-0.5 text-xs text-slate-500 dark:text-slate-400">
                {t('renderedContent')}
              </div>
              <pre className="m-0 max-h-60 overflow-auto whitespace-pre-wrap rounded border border-slate-200/70 bg-white/60 p-2 text-xs dark:border-[#243247] dark:bg-[#0b1220]">
                {renderResult.content ?? ''}
              </pre>
            </div>
          </div>
        )}
      </ModalForm>
    </ContentContainer>
  );
};

export default NotificationTemplatePage;
