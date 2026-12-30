import { useEffect, useRef, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import {
  Alert,
  App,
  Button,
  Card,
  Col,
  Form,
  Input,
  Radio,
  Row,
  Select,
  Space,
  Spin,
  Typography,
} from 'antd';
import { ArrowLeftOutlined, SaveOutlined, SendOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { PaginationQuery } from '@go-wind/admin-react';
import {
  fetchListMessageCategories,
  useGetInternalMessage,
  useSendMessage,
  useUpdateInternalMessage,
} from '@/api/hooks/internal-message';
import { fetchListUsers } from '@/api/hooks/user';
import { Editor, EditorType } from '@/components/common/Editor';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { getStatusOptions, getTypeOptions } from '../constants';

const LIST_PATH = '/internal-message/messages';

const normalizeId = (v?: string | number | null) => {
  if (v === undefined || v === null || v === '' || String(v) === '0') return undefined;
  return String(v);
};

/**
 * 内部消息独立编辑页（新建 / 编辑）：
 * 左栏宽幅编辑标题与富文本正文，右栏配置状态、类型、分类与发送范围。
 */
const InternalMessageEditor = () => {
  const { id } = useParams<{ id?: string }>();
  const isEdit = !!id;
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { t } = useTranslation('internal-message');
  const { message, modal } = App.useApp();

  const [form] = Form.useForm();
  const dirtyRef = useRef(false);
  const [sendScope, setSendScope] = useState<'ALL' | 'USERS'>('ALL');
  const [categories, setCategories] = useState<{ label: string; value: string }[]>([]);
  const [users, setUsers] = useState<{ label: string; value: string }[]>([]);
  const [submitting, setSubmitting] = useState(false);

  const detailQuery = useGetInternalMessage(
    { id: id ?? '' },
    { enabled: isEdit && !!id },
  );

  // 加载启用中的消息分类（平级列表，直接用 Select）
  useEffect(() => {
    fetchListMessageCategories(new PaginationQuery({ formValues: { is_enabled: true } }))
      .then((res) => {
        const items = res?.items || [];
        setCategories(
          items.map((c: any) => ({
            value: String(c.id),
            label: c.name || String(c.id),
          })),
        );
      })
      .catch((err) => {
        console.error('Failed to load message categories:', err);
        setCategories([]);
      });
  }, []);

  // 新建模式加载用户列表供「指定用户」选择
  useEffect(() => {
    if (isEdit) return;
    fetchListUsers(new PaginationQuery({ paging: { page: 1, pageSize: 200 } }))
      .then((res) => {
        setUsers(
          (res?.items || []).map((u: any) => ({
            label: u.nickname ? `${u.nickname} (${u.username})` : u.username,
            value: String(u.id),
          })),
        );
      })
      .catch((err) => {
        console.error('Failed to load users for target selection:', err);
        setUsers([]);
      });
  }, [isEdit]);

  // 编辑模式回填数据
  useEffect(() => {
    if (!isEdit || !detailQuery.data) return;
    const data = detailQuery.data;
    form.setFieldsValue({
      status: data.status || 'DRAFT',
      type: (data as any).type || 'NOTIFICATION',
      categoryId: normalizeId((data as any).categoryId),
      title: data.title || '',
      content: (data as any).content || '',
    });
    dirtyRef.current = false;
  }, [isEdit, detailQuery.data, form]);

  const sendMessageMutation = useSendMessage({
    onSuccess: () => {
      message.success(t('createSuccess'));
      dirtyRef.current = false;
      queryClient.invalidateQueries({ queryKey: ['listInternalMessages'] });
      navigate(LIST_PATH);
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  const updateMutation = useUpdateInternalMessage({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      dirtyRef.current = false;
      queryClient.invalidateQueries({ queryKey: ['listInternalMessages'] });
      queryClient.invalidateQueries({ queryKey: ['getInternalMessage'] });
      navigate(LIST_PATH);
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  const handleBack = () => {
    if (!dirtyRef.current) {
      navigate(LIST_PATH);
      return;
    }
    modal.confirm({
      title: t('unsavedTitle'),
      content: t('unsavedDesc'),
      okText: t('leaveConfirm'),
      cancelText: t('common:button.cancel'),
      onOk: () => navigate(LIST_PATH),
    });
  };

  const handleFinish = async (values: any) => {
    setSubmitting(true);
    try {
      if (!isEdit) {
        const { sendScope: scope, targetUserIds, ...rest } = values;
        await sendMessageMutation.mutateAsync(
          scope === 'USERS' ? { ...rest, targetUserIds } : { ...rest, targetAll: true },
        );
      } else if (id) {
        await updateMutation.mutateAsync({ id, values });
      }
    } finally {
      setSubmitting(false);
    }
  };

  const statusWatch = Form.useWatch('status', form);
  const submitLabel = !isEdit
    ? statusWatch === 'DRAFT'
      ? t('saveDraft')
      : t('sendNow')
    : t('common:button.submit');

  return (
    <ContentContainer heightMode="auto" scrollable padding="16px">
      <Card styles={{ body: { padding: '12px 20px' } }}>
        <div
          style={{
            display: 'flex',
            flexWrap: 'wrap',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 12,
          }}
        >
          <Space size={12}>
            <Button icon={<ArrowLeftOutlined />} onClick={handleBack}>
              {t('backToList')}
            </Button>
            <Typography.Title level={5} style={{ margin: 0 }}>
              {isEdit ? t('drawerUpdate') : t('drawerCreate')}
            </Typography.Title>
          </Space>
          <Space size={8}>
            <Button onClick={handleBack}>{t('common:button.cancel')}</Button>
            <Button
              type="primary"
              icon={!isEdit && statusWatch !== 'DRAFT' ? <SendOutlined /> : <SaveOutlined />}
              loading={submitting || sendMessageMutation.isPending || updateMutation.isPending}
              onClick={() => form.submit()}
            >
              {submitLabel}
            </Button>
          </Space>
        </div>
      </Card>

      {isEdit && detailQuery.isPending ? (
        <Card style={{ marginTop: 16 }}>
          <Spin style={{ display: 'block', margin: '48px auto' }} />
        </Card>
      ) : (
        <Form
          form={form}
          layout="vertical"
          initialValues={{
            status: 'DRAFT',
            type: 'NOTIFICATION',
            sendScope: 'ALL',
          }}
          onValuesChange={() => {
            dirtyRef.current = true;
          }}
          onFinish={handleFinish}
          style={{ marginTop: 16 }}
        >
          <Row gutter={[16, 16]} align="top">
            {/* 左栏：标题 + 富文本正文 */}
            <Col xs={24} lg={16}>
              <Card>
                <Form.Item
                  name="title"
                  label={t('title')}
                  rules={[{ required: true, message: t('requiredTitle') }]}
                >
                  <Input
                    size="large"
                    allowClear
                    showCount
                    maxLength={200}
                    placeholder={t('titlePlaceholder')}
                  />
                </Form.Item>

                <Form.Item
                  name="content"
                  label={t('content')}
                  rules={[{ required: true, message: t('requiredContent') }]}
                  style={{ marginBottom: 0 }}
                >
                  <Editor
                    editorType={EditorType.RICH_TEXT}
                    height={560}
                    placeholder={t('contentPlaceholder')}
                  />
                </Form.Item>
              </Card>
            </Col>

            {/* 右栏：属性与发送范围 */}
            <Col xs={24} lg={8}>
              <Card title={t('publishSettings')}>
                <Form.Item
                  name="status"
                  label={t('status')}
                  rules={[{ required: true, message: t('requiredStatus') }]}
                >
                  <Select
                    showSearch
                    optionFilterProp="label"
                    placeholder={t('statusPlaceholder')}
                    options={getStatusOptions(t)}
                  />
                </Form.Item>

                <Form.Item
                  name="type"
                  label={t('type')}
                  rules={[{ required: true, message: t('requiredType') }]}
                >
                  <Select
                    showSearch
                    optionFilterProp="label"
                    placeholder={t('typePlaceholder')}
                    options={getTypeOptions(t)}
                  />
                </Form.Item>

                <Form.Item
                  name="categoryId"
                  label={t('categoryId')}
                  rules={[{ required: true, message: t('requiredCategoryId') }]}
                >
                  <Select
                    showSearch
                    allowClear
                    optionFilterProp="label"
                    placeholder={t('categoryIdPlaceholder')}
                    options={categories}
                  />
                </Form.Item>

                {!isEdit && (
                  <>
                    <Form.Item name="sendScope" label={t('sendScope')}>
                      <Radio.Group
                        optionType="button"
                        buttonStyle="solid"
                        onChange={(e) => setSendScope(e.target.value)}
                        options={[
                          { label: t('sendScopeAll'), value: 'ALL' },
                          { label: t('sendScopeUsers'), value: 'USERS' },
                        ]}
                      />
                    </Form.Item>

                    {sendScope === 'ALL' && statusWatch !== 'DRAFT' && (
                      <Alert
                        type="warning"
                        showIcon
                        title={t('sendAllWarning')}
                        style={{ marginBottom: 16 }}
                      />
                    )}

                    {sendScope === 'USERS' && (
                      <Form.Item
                        name="targetUserIds"
                        label={t('targetUsers')}
                        rules={[{ required: true, message: t('requiredTargetUsers') }]}
                      >
                        <Select
                          mode="multiple"
                          showSearch
                          allowClear
                          optionFilterProp="label"
                          placeholder={t('targetUsersPlaceholder')}
                          options={users}
                        />
                      </Form.Item>
                    )}

                    <div className="mt-2 rounded-lg border border-slate-200 bg-slate-50/60 p-3 text-xs leading-5 text-slate-600 dark:border-[#263349] dark:bg-[#161f30]/60 dark:text-slate-300">
                      <div className="mb-1 flex items-center justify-between">
                        <span className="font-medium text-slate-700 dark:text-slate-200">
                          {t('sendSummaryTitle')}
                        </span>
                        <span className="rounded bg-blue-500/15 px-1.5 py-0.5 text-[11px] leading-4 text-blue-600 dark:text-blue-400">
                          {statusWatch === 'DRAFT' ? t('statusDraft') : t('statusPublishNow')}
                        </span>
                      </div>
                      <div>
                        {t('targetScopeLabel')}
                        {sendScope === 'ALL' ? t('scopeAll') : t('scopeSelected')}
                      </div>
                      <div className="text-slate-400 dark:text-slate-400">
                        {statusWatch === 'DRAFT' ? t('draftHint') : t('publishHint')}
                      </div>
                    </div>
                  </>
                )}
              </Card>
            </Col>
          </Row>
        </Form>
      )}
    </ContentContainer>
  );
};

export default InternalMessageEditor;
