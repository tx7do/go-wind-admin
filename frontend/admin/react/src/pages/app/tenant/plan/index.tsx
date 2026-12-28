import { useState } from 'react';

import SplitPane from '@/components/common/SplitPane';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import PlanList from './PlanList';
import PlanQuotaList from './PlanQuotaList';

/**
 * 套餐管理页面
 * 使用 SplitPane 实现左右分栏布局：左侧套餐目录，右侧套餐配额（窄容器自动上下堆叠）
 */
const PlanManagement = () => {
  const [currentPlan, setCurrentPlan] = useState<any | null>(null);

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <SplitPane>
        <SplitPane.Panel
          collapsible
          defaultSize="48%"
          min="28%"
          max="72%"
          style={{ display: 'flex', flexDirection: 'column' }}
        >
          <PlanList
            currentPlanId={currentPlan?.id ?? null}
            onPlanSelect={(plan) => setCurrentPlan(plan)}
          />
        </SplitPane.Panel>
        <SplitPane.Panel style={{ display: 'flex', flexDirection: 'column' }}>
          <PlanQuotaList planId={currentPlan?.id ?? null} plan={currentPlan} />
        </SplitPane.Panel>
      </SplitPane>
    </ContentContainer>
  );
};

export default PlanManagement;
