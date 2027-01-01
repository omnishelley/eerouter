<template>
  <div class="page">
    <!-- loading skeleton -->
    <template v-if="loading && !model">
      <div class="header-skeleton">
        <div class="skeleton" style="width: 120px; height: 12px" />
        <div class="skeleton" style="width: 280px; height: 28px; margin-top: 14px" />
        <div class="skeleton" style="width: 460px; max-width: 100%; height: 14px; margin-top: 12px" />
      </div>
      <div class="card"><div class="skeleton" style="height: 92px; margin: 18px; border-radius: 12px" /></div>
      <div class="vm-grid">
        <div class="card"><div class="skeleton" style="height: 420px; margin: 20px; border-radius: 12px" /></div>
        <div class="card"><div class="skeleton" style="height: 420px; margin: 20px; border-radius: 12px" /></div>
      </div>
    </template>

    <!-- load error -->
    <template v-else-if="loadError && !model">
      <PageHeader :title="t('route.virtualModels')" back="/virtual-models" :back-label="t('vmd.backToList')" />
      <section class="card">
        <EmptyState :title="t('vmd.loadErrorTitle')" :description="loadError">
          <template #actions>
            <button class="btn btn-secondary" type="button" @click="load">{{ t('common.retry') }}</button>
            <RouterLink class="btn btn-primary" to="/virtual-models">{{ t('vmd.backToListShort') }}</RouterLink>
          </template>
        </EmptyState>
      </section>
    </template>

    <template v-else-if="model">
      <PageHeader
        :title="model.model_id"
        :description="model.description || t('vmd.headerDesc', { account: model.virtual_account_name })"
        back="/virtual-models"
        :back-label="t('route.virtualModels')"
      >
        <template #actions>
          <button class="btn btn-secondary" type="button" @click="copyModelId">
            <Copy :size="15" /> {{ t('vmd.copyModelId') }}
          </button>
          <button class="btn btn-secondary" type="button" @click="openBasicEdit">
            <Pencil :size="15" /> {{ t('vm.editBasicTitle') }}
          </button>
        </template>
      </PageHeader>

      <!-- summary strip -->
      <section class="card info-strip" :aria-label="t('vmd.summaryAria')">
        <div class="info-item">
          <span class="info-icon"><ShieldCheck :size="18" /></span>
          <div>
            <div class="info-label">{{ t('vmd.account') }}</div>
            <div class="info-value">{{ model.virtual_account_name }}</div>
          </div>
        </div>
        <div class="info-item">
          <span class="info-icon"><ScanText :size="18" /></span>
          <div>
            <div class="info-label">{{ t('vm.contextWindow') }}</div>
            <div class="info-value num">{{ formatNumber(model.context_window) }} <small>tokens</small></div>
          </div>
        </div>
        <div class="info-item">
          <span class="info-icon"><ArrowUpFromLine :size="18" /></span>
          <div>
            <div class="info-label">{{ t('vm.maxOutput') }}</div>
            <div class="info-value num">{{ formatNumber(model.max_output_tokens) }} <small>tokens</small></div>
          </div>
        </div>
        <div class="info-item info-status">
          <div>
            <div class="info-label">{{ t('vmd.modelStatus') }}</div>
            <div class="status-line">
              <ToggleSwitch :model-value="model.enabled" :disabled="togglingModel" :label="t('vm.enableLabelPlain')" @update:model-value="toggleModelEnabled" />
              <span class="status-text" :class="{ off: !model.enabled }">{{ model.enabled ? t('common.enabled') : t('common.disabled') }}</span>
            </div>
          </div>
        </div>
      </section>

      <div class="vm-grid">
        <!-- left column -->
        <div class="vm-main">
          <!-- routing configuration -->
          <section class="card">
            <div class="card-head with-border route-head">
              <div>
                <h2 class="card-title">{{ t('vmd.routingTitle') }}</h2>
                <p class="card-sub">{{ t('vmd.routingDesc') }}</p>
              </div>
              <div class="route-actions">
                <span v-if="routingDirty" class="dirty-flag"><i /> {{ t('vmd.unsaved') }}</span>
                <button class="btn btn-secondary btn-sm" type="button" :disabled="!routingDirty || routingSaving" @click="resetRouting">{{ t('common.reset') }}</button>
                <button class="btn btn-primary btn-sm" type="button" :disabled="!routingDirty || routingSaving" @click="saveRouting">
                  <span v-if="routingSaving" class="spinner" />
                  {{ t('vmd.saveRouting') }}
                </button>
              </div>
            </div>
            <div class="card-body routing-body">
              <div v-if="routingError" class="banner banner-danger" role="alert">
                <AlertCircle :size="16" />
                <span>{{ routingError }}</span>
              </div>

              <div class="sub-block">
                <div class="subhead">{{ t('vmd.routingMode') }}</div>
                <div class="mode-grid" role="radiogroup" :aria-label="t('vmd.routingMode')">
                  <button
                    type="button"
                    role="radio"
                    :aria-checked="routing.routing_mode === 'preset'"
                    class="choice"
                    :class="{ active: routing.routing_mode === 'preset' }"
                    @click="setMode('preset')"
                  >
                    <span class="choice-radio" aria-hidden="true"><Check v-if="routing.routing_mode === 'preset'" :size="12" :stroke-width="3" /></span>
                    <span class="choice-main">
                      <span class="choice-title"><SlidersHorizontal :size="15" /> {{ t('preview.presetMode') }}</span>
                      <span class="choice-desc">{{ t('vmd.presetDesc') }}</span>
                    </span>
                  </button>
                  <button
                    type="button"
                    role="radio"
                    :aria-checked="routing.routing_mode === 'rules'"
                    class="choice"
                    :class="{ active: routing.routing_mode === 'rules' }"
                    @click="setMode('rules')"
                  >
                    <span class="choice-radio" aria-hidden="true"><Check v-if="routing.routing_mode === 'rules'" :size="12" :stroke-width="3" /></span>
                    <span class="choice-main">
                      <span class="choice-title"><ListFilter :size="15" /> {{ t('vmd.customRules') }}</span>
                      <span class="choice-desc">{{ t('vmd.rulesDesc') }}</span>
                    </span>
                  </button>
                </div>
              </div>

              <div class="sub-block">
                <div class="subhead">{{ routing.routing_mode === 'rules' ? t('vmd.defaultStrategy') : t('vmd.strategy') }}</div>
                <p class="subhint">
                  {{ routing.routing_mode === 'rules' ? t('vmd.defaultStrategyHint') : t('vmd.strategyHint') }}
                </p>
                <div class="strategy-grid" role="radiogroup" :aria-label="t('vmd.strategy')">
                  <button
                    v-for="st in strategies"
                    :key="st.value"
                    type="button"
                    role="radio"
                    :aria-checked="routing.routing_strategy === st.value"
                    class="strategy"
                    :class="{ active: routing.routing_strategy === st.value }"
                    @click="routing.routing_strategy = st.value"
                  >
                    <span class="strategy-top">
                      <span class="strategy-icon"><component :is="st.icon" :size="17" /></span>
                      <span class="strategy-title">{{ st.title }}</span>
                      <Check v-if="routing.routing_strategy === st.value" :size="15" class="strategy-check" />
                    </span>
                    <span class="strategy-desc">{{ st.desc }}</span>
                    <code class="strategy-key">{{ st.value }}</code>
                  </button>
                </div>
              </div>

              <!-- custom rules -->
              <template v-if="routing.routing_mode === 'rules'">
                <hr class="divider" />
                <div class="rules-head">
                  <div>
                    <div class="subhead">{{ t('vmd.customRules') }}</div>
                    <p class="subhint">{{ t('vmd.rulesHint') }}</p>
                  </div>
                  <button class="btn btn-secondary btn-sm" type="button" @click="addRule"><Plus :size="14" /> {{ t('vmd.addRule') }}</button>
                </div>

                <div class="fallback-row">
                  <div>
                    <div class="fallback-title">{{ t('vmd.fallbackTitle') }}</div>
                    <div class="field-hint">
                      {{ t('vmd.fallbackHint') }}
                    </div>
                  </div>
                  <ToggleSwitch v-model="routing.rule_fallback" :label="t('vmd.fallbackTitle')" />
                </div>

                <div v-if="routing.routing_rules.length === 0" class="rules-empty">
                  <ListFilter :size="22" />
                  <div class="rules-empty-title">{{ t('vmd.noRulesTitle') }}</div>
                  <p>{{ t('vmd.noRulesDesc') }}</p>
                  <button class="btn btn-secondary btn-sm" type="button" @click="addRule"><Plus :size="14" /> {{ t('vmd.addFirstRule') }}</button>
                </div>

                <div v-else class="rules-list">
                  <div v-for="(rule, idx) in routing.routing_rules" :key="rule.id" class="rule" :class="{ off: !rule.enabled }">
                    <div class="rule-head">
                      <div class="rule-title">
                        <span class="rule-no num">{{ idx + 1 }}</span>
                        <input v-model="rule.name" class="input input-sm rule-name" type="text" maxlength="80" :placeholder="t('vmd.ruleNamePlaceholder')" :aria-label="t('vmd.ruleNameAria', { n: idx + 1 })" />
                      </div>
                      <div class="rule-tools">
                        <span class="rule-enable-text">{{ rule.enabled ? t('common.enabled') : t('common.disabled') }}</span>
                        <ToggleSwitch v-model="rule.enabled" :label="t('vmd.enableRuleAria', { n: idx + 1 })" />
                        <button class="btn btn-ghost btn-icon btn-sm danger" type="button" :title="t('vmd.deleteRule')" :aria-label="t('vmd.deleteRuleAria', { n: idx + 1 })" @click="removeRule(idx)">
                          <Trash2 :size="15" />
                        </button>
                      </div>
                    </div>

                    <div class="field">
                      <label class="label" :for="`rule-cond-${rule.id}`">{{ t('vmd.condition') }}</label>
                      <input
                        :id="`rule-cond-${rule.id}`"
                        v-model="rule.condition"
                        class="input input-sm input-mono"
                        type="text"
                        spellcheck="false"
                        autocomplete="off"
                        :placeholder="t('vmd.conditionPlaceholder')"
                      />
                      <div class="preset-row">
                        <button v-for="p in conditionPresets" :key="p.label" type="button" class="preset" :title="p.expr" @click="insertPreset(rule, p.expr)">{{ p.label }}</button>
                      </div>
                      <span v-if="ruleIssue(rule)" class="field-error">{{ ruleIssue(rule) }}</span>
                      <span v-else class="field-hint">
                        {{ t('vmd.variablesLabel') }}: <code class="code">tokens</code>, <code class="code">max_output_tokens</code>, <code class="code">stream</code>, <code class="code">has_tools</code>, <code class="code">has_images</code>, <code class="code">message_count</code>, <code class="code">protocol</code>, <code class="code">user</code>, <code class="code">model</code>; {{ t('vmd.functionsLabel') }}: <code class="code">header("x-name")</code>, <code class="code">contains(a,b)</code>, <code class="code">startsWith(a,b)</code>, <code class="code">lower(a)</code>, <code class="code">len(a)</code>.
                      </span>
                    </div>

                    <div class="field">
                      <div class="row-between">
                        <span class="label">{{ t('vmd.targets') }} <span class="optional">{{ t('vmd.targetsHint') }}</span></span>
                        <span class="muted selected-count num">{{ t('vmd.selectedCount', { n: rule.targets.length }) }}</span>
                      </div>
                      <div v-if="targets.length" class="target-picker">
                        <button
                          v-for="tgt in targets"
                          :key="tgt.id"
                          type="button"
                          class="target-opt"
                          :class="{ selected: rule.targets.includes(tgt.id), unusable: !targetUsable(tgt) }"
                          :aria-pressed="rule.targets.includes(tgt.id)"
                          @click="toggleRuleTarget(rule, tgt.id)"
                        >
                          <span class="opt-order num">{{ rule.targets.includes(tgt.id) ? rule.targets.indexOf(tgt.id) + 1 : '' }}</span>
                          <span class="opt-main">
                            <span class="opt-name"><span class="mono">{{ tgt.model_id }}</span><span class="opt-account">{{ tgt.real_account_name }}</span></span>
                            <span class="opt-sub">{{ targetSummary(tgt) }}</span>
                          </span>
                        </button>
                      </div>
                      <div v-else class="no-target-hint">{{ t('vmd.noTargetsHint') }}</div>
                    </div>
                  </div>
                </div>
              </template>
            </div>
          </section>

          <!-- mappings -->
          <section class="card">
            <div class="card-head">
              <div>
                <h2 class="card-title">{{ t('vmd.mappingsTitle') }}</h2>
                <p class="card-sub">{{ t('vmd.mappingsDesc') }}</p>
              </div>
              <button class="btn btn-secondary btn-sm" type="button" @click="openAddModal">
                <Plus :size="14" /> {{ t('vmd.addMapping') }}
              </button>
            </div>

            <template v-if="targets.length">
              <div class="table-wrap mappings-wrap">
                <table class="data-table">
                  <thead>
                    <tr>
                      <th>{{ t('vmd.priority') }} <span class="th-hint">{{ t('vmd.smallerFirst') }}</span></th>
                      <th>{{ t('vmd.realModelAccount') }}</th>
                      <th>{{ t('vmd.supportedFormats') }}</th>
                      <th>{{ t('vmd.weight') }}</th>
                      <th>{{ t('common.status') }}</th>
                      <th class="col-right">{{ t('common.actions') }}</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="tgt in targets" :key="tgt.id" :class="{ 'row-disabled': !tgt.enabled }">
                      <td>
                        <input
                          class="input input-sm num inline-num"
                          type="number"
                          min="0"
                          max="1000000"
                          step="1"
                          :value="tgt.priority"
                          :disabled="busyTargetIds.has(tgt.id)"
                          :aria-label="t('vmd.priorityAria', { name: tgt.model_id })"
                          @change="(e) => onTargetNumberChange(tgt, 'priority', e)"
                        />
                      </td>
                      <td>
                        <div class="cell-main mono">{{ tgt.model_id }}</div>
                        <div class="cell-sub">
                          {{ tgt.real_account_name }}
                          <span v-if="targetIssue(tgt)" class="warn-inline"> · {{ targetIssue(tgt) }}</span>
                        </div>
                      </td>
                      <td>
                        <div class="proto-badges">
                          <span v-if="tgt.openai_enabled" class="badge badge-info">OpenAI</span>
                          <span v-if="tgt.anthropic_enabled" class="badge badge-warning">Anthropic</span>
                          <span v-if="!tgt.openai_enabled && !tgt.anthropic_enabled" class="badge badge-danger">{{ t('vmd.noFormat') }}</span>
                        </div>
                      </td>
                      <td>
                        <input
                          class="input input-sm num inline-num weight-num"
                          type="number"
                          min="1"
                          max="10000"
                          step="1"
                          :value="tgt.weight"
                          :disabled="busyTargetIds.has(tgt.id)"
                          :aria-label="t('vmd.weightAria', { name: tgt.model_id })"
                          @change="(e) => onTargetNumberChange(tgt, 'weight', e)"
                        />
                      </td>
                      <td>
                        <div class="status-cell">
                          <ToggleSwitch
                            :model-value="tgt.enabled"
                            :disabled="busyTargetIds.has(tgt.id)"
                            :label="tgt.enabled ? t('vmd.disableTargetLabel', { name: tgt.model_id }) : t('vmd.enableTargetLabel', { name: tgt.model_id })"
                            @update:model-value="(v) => toggleTargetEnabled(tgt, v)"
                          />
                          <span class="status-text" :class="{ off: !tgt.enabled }">{{ tgt.enabled ? t('common.enabled') : t('common.disabled') }}</span>
                        </div>
                      </td>
                      <td class="col-right">
                        <button class="btn btn-ghost btn-icon btn-sm danger" type="button" :title="t('vmd.deleteMapping')" :aria-label="t('vmd.deleteMappingAria', { name: tgt.model_id })" @click="removeTarget(tgt)">
                          <Trash2 :size="15" />
                        </button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
              <div class="mapping-foot">
                <Info :size="13" />
                <span>{{ t('vmd.mappingFoot') }}</span>
              </div>
            </template>

            <EmptyState
              v-else
              :title="t('vmd.emptyMappingsTitle')"
              :description="t('vmd.emptyMappingsDesc')"
            >
              <template #icon><Waypoints :size="21" /></template>
              <template #actions>
                <button class="btn btn-primary" type="button" @click="openAddModal"><Plus :size="16" /> {{ t('vmd.addMapping') }}</button>
              </template>
            </EmptyState>
          </section>
        </div>

        <!-- right column: preview -->
        <aside class="vm-side">
          <RoutePreviewPanel
            :model-id="model.id"
            :dirty="routingDirty"
            :saving="routingSaving"
            :stamp="previewStamp"
            @save="saveRouting"
          />
        </aside>
      </div>

      <!-- basic info edit modal -->
      <AppModal
        :open="basicOpen"
        size="md"
        :title="t('vm.editBasicTitle')"
        :subtitle="t('vmd.basicSubtitle')"
        :busy="basicSaving"
        @close="closeBasicEdit"
      >
        <form id="basic-form" class="stack" novalidate @submit.prevent="submitBasic">
          <div v-if="basicError" class="banner banner-danger" role="alert">
            <AlertCircle :size="16" />
            <span>{{ basicError }}</span>
          </div>
          <div class="field">
            <label class="label" for="vb-model-id">{{ t('vm.modelId') }}</label>
            <input id="vb-model-id" v-model.trim="basicForm.model_id" class="input input-mono" type="text" spellcheck="false" autocomplete="off" />
            <span class="field-hint">{{ t('vmd.modelIdEditHint') }}</span>
          </div>
          <div class="form-grid">
            <div class="field">
              <label class="label" for="vb-ctx">{{ t('vm.contextWindow') }}</label>
              <input id="vb-ctx" v-model="basicForm.context_window" class="input num" type="number" min="1" step="1" inputmode="numeric" />
              <span class="field-hint">{{ t('vmd.contextDefaultHint') }}</span>
            </div>
            <div class="field">
              <label class="label" for="vb-max">{{ t('vm.maxOutput') }}</label>
              <input id="vb-max" v-model="basicForm.max_output_tokens" class="input num" type="number" min="1" step="1" inputmode="numeric" />
              <span class="field-hint">{{ t('vmd.maxOutputHint') }}</span>
            </div>
          </div>
          <div class="field">
            <label class="label" for="vb-desc">{{ t('common.description') }} <span class="optional">{{ t('common.optional') }}</span></label>
            <textarea id="vb-desc" v-model="basicForm.description" class="textarea" maxlength="500"></textarea>
          </div>
          <div class="switch-row">
            <div>
              <div class="switch-title">{{ t('vm.enableModel') }}</div>
              <div class="field-hint">{{ t('vm.enableHint') }}</div>
            </div>
            <ToggleSwitch v-model="basicForm.enabled" :label="t('vm.enableLabelPlain')" />
          </div>
        </form>
        <template #footer>
          <button class="btn btn-secondary" type="button" :disabled="basicSaving" @click="closeBasicEdit">{{ t('common.cancel') }}</button>
          <button class="btn btn-primary" type="submit" form="basic-form" :disabled="basicSaving">
            <span v-if="basicSaving" class="spinner" />
            {{ t('common.saveChanges') }}
          </button>
        </template>
      </AppModal>

      <!-- add mapping modal -->
      <AppModal
        :open="addOpen"
        size="lg"
        :title="t('vmd.addMappingTitle')"
        :subtitle="t('vmd.addMappingSubtitle')"
        :busy="addSaving"
        @close="closeAddModal"
      >
        <div class="stack">
          <div v-if="addError" class="banner banner-danger" role="alert">
            <AlertCircle :size="16" />
            <span>{{ addError }}</span>
          </div>

          <div class="search-box">
            <Search :size="16" />
            <input v-model="addSearch" class="input" type="search" :placeholder="t('vmd.addSearchPlaceholder')" :aria-label="t('vmd.addSearchAria')" />
          </div>

          <div v-if="addLoading" class="pick-loading">
            <div v-for="i in 4" :key="i" class="skeleton" style="height: 48px; border-radius: 10px" />
          </div>

          <EmptyState
            v-else-if="allRealModels.length === 0"
            :title="t('rm.emptyTitle')"
            :description="t('vmd.needRealModelsDesc')"
          >
            <template #icon><Cpu :size="21" /></template>
            <template #actions>
              <RouterLink class="btn btn-secondary btn-sm" to="/real-models" @click="addOpen = false">{{ t('vmd.goAddRealModels') }}</RouterLink>
            </template>
          </EmptyState>

          <div v-else-if="availableModels.length === 0" class="pick-none">
            <CheckCircle2 :size="20" />
            <span>{{ t('vmd.allMapped') }}</span>
          </div>

          <template v-else>
            <div v-if="filteredAvailable.length" class="pick-list">
              <label v-for="m in filteredAvailable" :key="m.id" class="checkbox pick-row" :class="{ checked: addSelected.has(m.id), off: !m.enabled }">
                <input type="checkbox" :checked="addSelected.has(m.id)" @change="togglePick(m.id)" />
                <span class="grow pick-main">
                  <span class="pick-top">
                    <span class="mono pick-model">{{ m.model_id }}</span>
                    <span class="pick-account">{{ m.account_name }}</span>
                    <span v-if="!m.enabled" class="badge badge-danger">{{ t('vmd.modelDisabled') }}</span>
                    <span v-if="accountOf(m) && accountOf(m)!.enabled === false" class="badge badge-danger">{{ t('vmd.accountDisabled') }}</span>
                    <span v-if="accountOf(m) && accountOf(m)!.openai_enabled" class="badge badge-info">OpenAI</span>
                    <span v-if="accountOf(m) && accountOf(m)!.anthropic_enabled" class="badge badge-warning">Anthropic</span>
                  </span>
                  <span class="pick-sub">{{ t('vmd.contextMaxInline', { ctx: compactNumber(m.context_window), max: compactNumber(m.max_output_tokens) }) }}</span>
                </span>
              </label>
            </div>
            <div v-else class="pick-none">
              <Search :size="18" />
              <span>{{ t('vmd.noSearchMatch', { q: addSearch }) }}</span>
            </div>

            <div class="form-grid add-options">
              <div class="field">
                <label class="label" for="add-priority">{{ t('vmd.initialPriority') }}</label>
                <input id="add-priority" v-model="addPriority" class="input num" type="number" min="0" max="1000000" step="1" inputmode="numeric" />
                <span class="field-hint">{{ t('vmd.initialPriorityHint') }}</span>
              </div>
              <div class="field">
                <label class="label" for="add-weight">{{ t('vmd.initialWeight') }}</label>
                <input id="add-weight" v-model="addWeight" class="input num" type="number" min="1" max="10000" step="1" inputmode="numeric" />
                <span class="field-hint">{{ t('vmd.initialWeightHint') }}</span>
              </div>
            </div>

            <div class="switch-row">
              <div>
                <div class="switch-title">{{ t('vmd.enableOnAdd') }}</div>
                <div class="field-hint">{{ t('vmd.enableOnAddHint') }}</div>
              </div>
              <ToggleSwitch v-model="addEnabled" :label="t('vmd.enableOnAddLabel')" />
            </div>
          </template>
        </div>

        <template #footer>
          <button class="btn btn-secondary" type="button" :disabled="addSaving" @click="closeAddModal">{{ t('common.cancel') }}</button>
          <button class="btn btn-primary" type="button" :disabled="addSaving || addLoading || addSelected.size === 0" @click="submitAdd">
            <span v-if="addSaving" class="spinner" />
            {{ t('vmd.addSelected', { n: addSelected.size }) }}
          </button>
        </template>
      </AppModal>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { onBeforeRouteLeave, useRoute } from 'vue-router'
import {
  AlertCircle,
  ArrowUpFromLine,
  Check,
  CheckCircle2,
  Copy,
  Cpu,
  Info,
  ListFilter,
  ListOrdered,
  Pencil,
  Plus,
  Repeat2,
  Scale,
  ScanText,
  Search,
  ShieldCheck,
  SlidersHorizontal,
  Timer,
  Trash2,
  Waypoints,
} from 'lucide-vue-next'
import PageHeader from '@/components/PageHeader.vue'
import AppModal from '@/components/AppModal.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import EmptyState from '@/components/EmptyState.vue'
import RoutePreviewPanel from '@/components/RoutePreviewPanel.vue'
import { api } from '@/api'
import { ApiError } from '@/api/http'
import type { RealAccount, RealModel, RoutingMode, RoutingRule, RoutingStrategy, Target, VirtualModel } from '@/api/types'
import { confirmDialog } from '@/composables/confirm'
import { useToast } from '@/composables/toast'
import { compactNumber, formatNumber } from '@/utils/format'
import { t } from '@/i18n'

const route = useRoute()
const toast = useToast()
const vmId = computed(() => Number(route.params.id))

const loading = ref(true)
const loadError = ref('')
const model = ref<VirtualModel | null>(null)
const targets = ref<Target[]>([])
const togglingModel = ref(false)

// ---------- routing state ----------
interface RoutingForm {
  routing_mode: RoutingMode
  routing_strategy: RoutingStrategy
  rule_fallback: boolean
  routing_rules: RoutingRule[]
}

function extractRouting(m: VirtualModel): RoutingForm {
  return {
    routing_mode: m.routing_mode,
    routing_strategy: m.routing_strategy,
    rule_fallback: m.rule_fallback,
    routing_rules: (m.routing_rules || []).map((r) => ({
      id: r.id,
      name: r.name,
      condition: r.condition,
      targets: [...(r.targets || [])],
      enabled: r.enabled,
    })),
  }
}
function cloneRouting(r: RoutingForm): RoutingForm {
  return {
    routing_mode: r.routing_mode,
    routing_strategy: r.routing_strategy,
    rule_fallback: r.rule_fallback,
    routing_rules: r.routing_rules.map((x) => ({ ...x, targets: [...x.targets] })),
  }
}
function routingSignature(r: RoutingForm): string {
  return JSON.stringify({
    mode: r.routing_mode,
    strategy: r.routing_strategy,
    fallback: r.rule_fallback,
    rules: r.routing_rules.map((x) => [x.id, x.name.trim(), x.condition.trim(), x.enabled, x.targets]),
  })
}

const emptyRouting = (): RoutingForm => ({ routing_mode: 'preset', routing_strategy: 'priority', rule_fallback: true, routing_rules: [] })
const routing = ref<RoutingForm>(emptyRouting())
const savedRouting = ref<RoutingForm>(emptyRouting())
const routingDirty = computed(() => routingSignature(routing.value) !== routingSignature(savedRouting.value))
const routingSaving = ref(false)
const routingError = ref('')
const previewStamp = ref(0)

const strategies = computed<Array<{ value: RoutingStrategy; title: string; desc: string; icon: unknown }>>(() => [
  { value: 'priority', title: t('strategy.priority'), desc: t('vmd.strategyPriorityDesc'), icon: ListOrdered },
  { value: 'weighted', title: t('strategy.weighted'), desc: t('vmd.strategyWeightedDesc'), icon: Scale },
  { value: 'round_robin', title: t('strategy.round_robin'), desc: t('vmd.strategyRoundRobinDesc'), icon: Repeat2 },
  { value: 'least_latency', title: t('strategy.least_latency'), desc: t('vmd.strategyLeastLatencyDesc'), icon: Timer },
])

const conditionPresets = computed(() => [
  { label: t('vmd.presetLongContext'), expr: 'tokens > 128000' },
  { label: t('preview.stream'), expr: 'stream' },
  { label: t('preview.tools'), expr: 'has_tools' },
  { label: t('preview.images'), expr: 'has_images' },
  { label: t('vmd.presetAnthropic'), expr: 'protocol == "anthropic"' },
  { label: t('vmd.presetHeader'), expr: 'header("x-route") == "fast"' },
  { label: t('vmd.presetUser'), expr: 'user contains "vip"' },
])

let loadSeq = 0
async function load() {
  const my = ++loadSeq
  if (!Number.isFinite(vmId.value) || vmId.value <= 0) {
    loading.value = false
    loadError.value = t('vmd.invalidId')
    return
  }
  loading.value = true
  loadError.value = ''
  try {
    const d = await api.getVirtualModel(vmId.value)
    if (my !== loadSeq) return
    model.value = d.model
    targets.value = d.targets
    savedRouting.value = extractRouting(d.model)
    routing.value = cloneRouting(savedRouting.value)
    routingError.value = ''
    previewStamp.value++
  } catch (e) {
    if (my !== loadSeq) return
    loadError.value = e instanceof ApiError ? e.message : t('vm.loadFailed')
  } finally {
    if (my === loadSeq) loading.value = false
  }
}

onMounted(load)

async function refreshTargetsOnly() {
  if (!model.value) return
  const wasDirty = routingDirty.value
  const d = await api.getVirtualModel(model.value.id)
  targets.value = d.targets
  model.value = d.model
  savedRouting.value = extractRouting(d.model)
  if (!wasDirty) routing.value = cloneRouting(savedRouting.value)
  previewStamp.value++
}

function setMode(mode: RoutingMode) {
  routing.value.routing_mode = mode
  routingError.value = ''
}

function resetRouting() {
  routing.value = cloneRouting(savedRouting.value)
  routingError.value = ''
}

function uid(): string {
  const c = globalThis.crypto as Crypto | undefined
  if (c && typeof c.randomUUID === 'function') return c.randomUUID()
  return 'rule-' + Date.now().toString(36) + '-' + Math.random().toString(36).slice(2, 8)
}

function addRule() {
  routing.value.routing_rules.push({ id: uid(), name: '', condition: '', targets: [], enabled: true })
  routingError.value = ''
}
function removeRule(idx: number) {
  routing.value.routing_rules.splice(idx, 1)
}
function insertPreset(rule: RoutingRule, expr: string) {
  const cur = rule.condition.trim()
  rule.condition = cur ? `${cur} and (${expr})` : expr
}
function toggleRuleTarget(rule: RoutingRule, targetId: number) {
  const i = rule.targets.indexOf(targetId)
  if (i >= 0) rule.targets.splice(i, 1)
  else rule.targets.push(targetId)
}

function targetUsable(tgt: Target) {
  return tgt.enabled && tgt.real_model_enabled && tgt.real_account_enabled
}
function targetIssue(tgt: Target): string {
  if (!tgt.real_account_enabled) return t('vmd.issueAccountDisabled')
  if (!tgt.real_model_enabled) return t('vmd.issueModelDisabled')
  if (!tgt.openai_enabled && !tgt.anthropic_enabled) return t('vmd.issueNoFormat')
  return ''
}
function targetSummary(tgt: Target): string {
  const protos: string[] = []
  if (tgt.openai_enabled) protos.push('OpenAI')
  if (tgt.anthropic_enabled) protos.push('Anthropic')
  let s = protos.length ? protos.join(' / ') : t('vmd.noProtocol')
  const issue = targetIssue(tgt)
  if (issue) s += ' · ' + issue
  return s
}

function ruleIssue(rule: RoutingRule): string | null {
  if (!rule.condition.trim()) return t('vmd.ruleConditionRequired')
  if (!rule.enabled) return null
  if (rule.targets.length === 0) return t('vmd.ruleTargetsRequired')
  const valid = new Set(targets.value.map((t) => t.id))
  if (rule.targets.some((id) => !valid.has(id))) return t('vmd.ruleTargetMissing')
  return null
}

async function saveRouting() {
  if (!model.value || routingSaving.value) return
  routingError.value = ''
  const rules = routing.value.routing_rules
  for (let i = 0; i < rules.length; i++) {
    const issue = ruleIssue(rules[i])
    if (issue) {
      const msg = t('vmd.ruleErrorPrefix', { n: i + 1, issue })
      routingError.value = msg
      toast.error(msg)
      return
    }
  }
  routingSaving.value = true
  try {
    const updated = await api.updateVirtualModel(model.value.id, {
      routing_mode: routing.value.routing_mode,
      routing_strategy: routing.value.routing_strategy,
      rule_fallback: routing.value.rule_fallback,
      routing_rules: rules.map((r) => ({
        id: r.id,
        name: r.name.trim(),
        condition: r.condition.trim(),
        targets: [...r.targets],
        enabled: r.enabled,
      })),
    })
    const merged: VirtualModel = { ...model.value, ...updated, routing_rules: updated.routing_rules || [] }
    model.value = merged
    savedRouting.value = extractRouting(merged)
    routing.value = cloneRouting(savedRouting.value)
    toast.success(t('vmd.routingSaved'))
    previewStamp.value++
  } catch (e) {
    const msg = e instanceof ApiError ? e.message : t('vmd.routingSaveFailed')
    routingError.value = msg
    toast.error(msg)
  } finally {
    routingSaving.value = false
  }
}

// ---------- model status toggle & copy ----------
async function toggleModelEnabled(enabled: boolean) {
  if (!model.value || togglingModel.value) return
  togglingModel.value = true
  try {
    const updated = await api.updateVirtualModel(model.value.id, { enabled })
    model.value.enabled = updated.enabled
    toast.success(enabled ? t('vmd.modelEnabled') : t('vmd.modelDisabledToast'))
  } catch (e) {
    toast.error(e instanceof ApiError ? e.message : t('common.updateStatusFailed'))
  } finally {
    togglingModel.value = false
  }
}

async function copyModelId() {
  if (!model.value) return
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(model.value.model_id)
    } else {
      const ta = document.createElement('textarea')
      ta.value = model.value.model_id
      ta.style.position = 'fixed'
      ta.style.opacity = '0'
      document.body.appendChild(ta)
      ta.select()
      document.execCommand('copy')
      document.body.removeChild(ta)
    }
    toast.success(t('vmd.modelIdCopied'))
  } catch {
    toast.error(t('common.copyFailed'))
  }
}

// ---------- basic info modal ----------
const basicOpen = ref(false)
const basicSaving = ref(false)
const basicError = ref('')
const basicForm = reactive({
  model_id: '',
  context_window: '',
  max_output_tokens: '',
  description: '',
  enabled: true,
})

function openBasicEdit() {
  if (!model.value) return
  basicForm.model_id = model.value.model_id
  basicForm.context_window = String(model.value.context_window)
  basicForm.max_output_tokens = String(model.value.max_output_tokens)
  basicForm.description = model.value.description
  basicForm.enabled = model.value.enabled
  basicError.value = ''
  basicOpen.value = true
}
function closeBasicEdit() {
  if (basicSaving.value) return
  basicOpen.value = false
}
function parseIntStrict(raw: string): number | null {
  const s = String(raw).trim()
  if (!/^\d+$/.test(s)) return null
  const n = Number(s)
  return Number.isSafeInteger(n) ? n : null
}

async function submitBasic() {
  if (!model.value || basicSaving.value) return
  basicError.value = ''
  const modelId = basicForm.model_id.trim()
  if (!modelId) {
    basicError.value = t('vm.modelIdRequired')
    return
  }
  if (!/^[A-Za-z0-9][A-Za-z0-9._:/-]{0,190}$/.test(modelId)) {
    basicError.value = t('vm.modelIdInvalid')
    return
  }
  const ctx = parseIntStrict(basicForm.context_window)
  if (ctx === null || ctx <= 0) {
    basicError.value = t('vm.contextInvalid')
    return
  }
  const maxOut = parseIntStrict(basicForm.max_output_tokens)
  if (maxOut === null || maxOut <= 0) {
    basicError.value = t('vm.maxOutputInvalid')
    return
  }
  if (maxOut > ctx) {
    basicError.value = t('vm.maxOutputTooLarge')
    return
  }
  basicSaving.value = true
  try {
    const updated = await api.updateVirtualModel(model.value.id, {
      virtual_account_id: model.value.virtual_account_id,
      model_id: modelId,
      context_window: ctx,
      max_output_tokens: maxOut,
      description: basicForm.description.trim(),
      enabled: basicForm.enabled,
    })
    const merged: VirtualModel = { ...model.value, ...updated, routing_rules: updated.routing_rules || [] }
    model.value = merged
    // Routing is not part of this form; keep baseline in sync with the server response.
    if (!routingDirty.value) {
      savedRouting.value = extractRouting(merged)
      routing.value = cloneRouting(savedRouting.value)
    }
    basicOpen.value = false
    toast.success(t('vmd.basicUpdated'))
  } catch (e) {
    basicError.value = e instanceof ApiError ? e.message : t('common.saveFailed')
  } finally {
    basicSaving.value = false
  }
}

// ---------- target inline edits ----------
const busyTargetIds = reactive(new Set<number>())
function sortTargets() {
  targets.value = [...targets.value].sort((a, b) => a.priority - b.priority || a.id - b.id)
}

async function onTargetNumberChange(tgt: Target, field: 'priority' | 'weight', ev: Event) {
  const input = ev.target as HTMLInputElement
  const raw = String(input.value).trim()
  const n = parseIntStrict(raw)
  const valid = field === 'priority' ? n !== null && n >= 0 && n <= 1_000_000 : n !== null && n >= 1 && n <= 10_000
  if (!valid) {
    input.value = String(tgt[field])
    toast.error(field === 'priority' ? t('vmd.priorityInvalid') : t('vmd.weightInvalid'))
    return
  }
  if (n === tgt[field]) {
    input.value = String(n)
    return
  }
  if (busyTargetIds.has(tgt.id)) return
  busyTargetIds.add(tgt.id)
  try {
    const updated = await api.updateTarget(tgt.id, { [field]: n })
    const idx = targets.value.findIndex((x) => x.id === tgt.id)
    if (idx >= 0) {
      targets.value[idx] = { ...targets.value[idx], priority: updated.priority, weight: updated.weight, enabled: updated.enabled }
    }
    if (field === 'priority') sortTargets()
    toast.success(field === 'priority' ? t('vmd.priorityUpdated') : t('vmd.weightUpdated'))
    previewStamp.value++
  } catch (e) {
    input.value = String(tgt[field])
    toast.error(e instanceof ApiError ? e.message : t('vmd.targetUpdateFailed'))
  } finally {
    busyTargetIds.delete(tgt.id)
  }
}

async function toggleTargetEnabled(tgt: Target, enabled: boolean) {
  if (busyTargetIds.has(tgt.id)) return
  busyTargetIds.add(tgt.id)
  try {
    const updated = await api.updateTarget(tgt.id, { enabled })
    const idx = targets.value.findIndex((x) => x.id === tgt.id)
    if (idx >= 0) targets.value[idx] = { ...targets.value[idx], enabled: updated.enabled }
    toast.success(enabled ? t('vmd.targetEnabledToast', { name: tgt.model_id }) : t('vmd.targetDisabledToast', { name: tgt.model_id }))
    previewStamp.value++
  } catch (e) {
    toast.error(e instanceof ApiError ? e.message : t('common.updateStatusFailed'))
  } finally {
    busyTargetIds.delete(tgt.id)
  }
}

async function removeTarget(tgt: Target) {
  const referenced = routing.value.routing_rules.some((r) => r.targets.includes(tgt.id))
  const ok = await confirmDialog({
    title: t('vmd.deleteMapping'),
    message: t('vmd.deleteMappingConfirm', { name: `${tgt.real_account_name} / ${tgt.model_id}`, extra: referenced ? t('vmd.deleteMappingReferenced') : '' }),
    confirmText: t('vmd.deleteMapping'),
    danger: true,
  })
  if (!ok) return
  try {
    await api.deleteTarget(tgt.id)
    // prune local (possibly unsaved) rule targets
    for (const r of routing.value.routing_rules) {
      r.targets = r.targets.filter((id) => id !== tgt.id)
    }
    toast.success(t('vmd.mappingDeleted'))
    await refreshTargetsOnly()
  } catch (e) {
    toast.error(e instanceof ApiError ? e.message : t('vmd.mappingDeleteFailed'))
  }
}

// ---------- add mapping modal ----------
const addOpen = ref(false)
const addLoading = ref(false)
const addSaving = ref(false)
const addError = ref('')
const addSearch = ref('')
const addPriority = ref('100')
const addWeight = ref('1')
const addEnabled = ref(true)
const allRealModels = ref<RealModel[]>([])
const realAccounts = ref<RealAccount[]>([])
const addSelected = reactive(new Set<number>())

const availableModels = computed(() => {
  const mapped = new Set(targets.value.map((t) => t.real_model_id))
  return allRealModels.value.filter((m) => !mapped.has(m.id))
})
const filteredAvailable = computed(() => {
  const q = addSearch.value.trim().toLowerCase()
  if (!q) return availableModels.value
  return availableModels.value.filter(
    (m) => m.model_id.toLowerCase().includes(q) || m.account_name.toLowerCase().includes(q),
  )
})
const accountMap = computed(() => {
  const mp = new Map<number, RealAccount>()
  for (const a of realAccounts.value) mp.set(a.id, a)
  return mp
})
function accountOf(m: RealModel): RealAccount | undefined {
  return accountMap.value.get(m.real_account_id)
}

async function loadAllRealModels(): Promise<RealModel[]> {
  const all: RealModel[] = []
  for (let p = 1; p <= 20; p++) {
    const res = await api.listRealModels({ page: p, page_size: 100 })
    all.push(...res.items)
    if (all.length >= res.total || res.items.length === 0) break
  }
  return all
}

async function openAddModal() {
  addOpen.value = true
  addError.value = ''
  addSearch.value = ''
  addPriority.value = '100'
  addWeight.value = '1'
  addEnabled.value = true
  addSelected.clear()
  addLoading.value = true
  try {
    const [models, accountsRes] = await Promise.all([
      loadAllRealModels(),
      api.listRealAccounts({ page: 1, page_size: 100 }),
    ])
    allRealModels.value = models
    realAccounts.value = accountsRes.items
  } catch (e) {
    addError.value = e instanceof ApiError ? e.message : t('vmd.loadRealModelsFailed')
  } finally {
    addLoading.value = false
  }
}

function closeAddModal() {
  if (addSaving.value) return
  addOpen.value = false
}
function togglePick(id: number) {
  if (addSelected.has(id)) addSelected.delete(id)
  else addSelected.add(id)
}

async function submitAdd() {
  if (!model.value || addSaving.value || addSelected.size === 0) return
  addError.value = ''
  const priority = parseIntStrict(addPriority.value)
  if (priority === null || priority < 0 || priority > 1_000_000) {
    addError.value = t('vmd.priorityInvalid')
    return
  }
  const weight = parseIntStrict(addWeight.value)
  if (weight === null || weight < 1 || weight > 10_000) {
    addError.value = t('vmd.weightInvalid')
    return
  }
  addSaving.value = true
  const ids = Array.from(addSelected)
  try {
    await api.addTargets(model.value.id, {
      real_model_ids: ids,
      priority,
      weight,
      enabled: addEnabled.value,
    })
    toast.success(t('vmd.mappingsAdded', { n: ids.length }))
    addOpen.value = false
    await refreshTargetsOnly()
  } catch (e) {
    addError.value = e instanceof ApiError ? e.message : t('vmd.addMappingFailed')
  } finally {
    addSaving.value = false
  }
}

// ---------- unsaved changes guard ----------
onBeforeRouteLeave(async () => {
  if (!routingDirty.value || routingSaving.value) return true
  return await confirmDialog({
    title: t('vmd.leaveTitle'),
    message: t('vmd.leaveMessage'),
    confirmText: t('vmd.leaveConfirm'),
    cancelText: t('vmd.leaveCancel'),
    danger: true,
  })
})

onBeforeUnmount(() => {
  loadSeq++
})
</script>

<style scoped>
.header-skeleton {
  padding: 4px 0 6px;
}

.vm-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.66fr) minmax(330px, 1fr);
  gap: 18px;
  align-items: start;
}

.vm-main {
  display: flex;
  flex-direction: column;
  gap: 18px;
  min-width: 0;
}

.vm-side {
  position: sticky;
  top: 20px;
  min-width: 0;
}

/* info strip */
.info-strip {
  display: grid;
  grid-template-columns: minmax(170px, 1.1fr) repeat(2, minmax(160px, 1fr)) minmax(150px, 0.9fr);
  padding: 16px 0;
}

.info-item {
  display: flex;
  align-items: flex-start;
  gap: 11px;
  padding: 0 22px;
  min-width: 0;
}

.info-item + .info-item {
  border-left: 1px solid var(--border);
}

.info-icon {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  background: var(--surface-muted);
  border: 1px solid var(--border);
  display: grid;
  place-items: center;
  color: var(--ink-2);
  flex: none;
}

.info-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--muted);
}

.info-value {
  margin-top: 4px;
  font-size: 15px;
  font-weight: 650;
  letter-spacing: -0.01em;
  color: var(--ink);
  line-height: 1.35;
  overflow-wrap: anywhere;
}

.info-value small {
  font-size: 11.5px;
  font-weight: 500;
  color: var(--muted);
  letter-spacing: 0;
}

.info-status {
  align-items: center;
}

.status-line {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 6px;
}

.status-text {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--green-ink);
  white-space: nowrap;
}

.status-text.off {
  color: var(--muted);
}

/* routing card */
.route-head {
  align-items: flex-start;
  flex-wrap: wrap;
}

.route-actions {
  display: flex;
  align-items: center;
  gap: 7px;
  flex-wrap: wrap;
}

.dirty-flag {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--amber-ink);
  white-space: nowrap;
}

.dirty-flag i {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--amber);
}

.routing-body {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.sub-block {
  display: flex;
  flex-direction: column;
  gap: 9px;
}

.subhead {
  font-size: 13px;
  font-weight: 650;
  color: var(--ink);
  letter-spacing: -0.005em;
}

.subhint {
  font-size: 12px;
  color: var(--muted);
  line-height: 1.6;
  margin-top: -4px;
}

.mode-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.choice {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  text-align: left;
  padding: 13px 14px;
  border-radius: 12px;
  border: 1px solid var(--border-strong);
  background: var(--surface);
  transition:
    background-color 0.15s ease,
    border-color 0.15s ease;
  min-width: 0;
}

.choice:hover {
  background: var(--surface-muted);
}

.choice.active {
  background: var(--brand-soft);
  border-color: var(--brand-line);
}

.choice-radio {
  width: 17px;
  height: 17px;
  border-radius: 50%;
  border: 1.5px solid var(--border-strong);
  display: grid;
  place-items: center;
  flex: none;
  margin-top: 1px;
  background: var(--surface);
  color: var(--brand-ink);
}

.choice.active .choice-radio {
  background: var(--brand);
  border-color: var(--brand-strong);
}

.choice-main {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.choice-title {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 13.5px;
  font-weight: 650;
  color: var(--ink);
}

.choice-desc {
  font-size: 12px;
  line-height: 1.55;
  color: var(--muted);
}

.strategy-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.strategy {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 6px;
  text-align: left;
  padding: 12px 13px;
  border-radius: 12px;
  border: 1px solid var(--border);
  background: var(--surface);
  transition:
    background-color 0.15s ease,
    border-color 0.15s ease;
  min-width: 0;
}

.strategy:hover {
  background: var(--surface-muted);
  border-color: var(--border-strong);
}

.strategy.active {
  background: var(--brand-soft);
  border-color: var(--brand-line);
}

.strategy-top {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
}

.strategy-icon {
  width: 28px;
  height: 28px;
  border-radius: 8px;
  background: var(--surface-muted);
  border: 1px solid var(--border);
  display: grid;
  place-items: center;
  color: var(--ink-2);
  flex: none;
}

.strategy.active .strategy-icon {
  background: var(--brand);
  border-color: var(--brand-strong);
  color: var(--brand-ink);
}

.strategy-title {
  font-size: 13px;
  font-weight: 650;
  color: var(--ink);
  flex: 1;
}

.strategy-check {
  color: oklch(0.36 0.11 130);
  flex: none;
}

.strategy-desc {
  font-size: 12px;
  line-height: 1.55;
  color: var(--muted);
}

.strategy-key {
  font-family: var(--font-mono);
  font-size: 10.5px;
  color: var(--ink-3);
  background: transparent;
  border: none;
  padding: 0;
}

.rules-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.rules-head .subhint {
  margin-top: 2px;
}

.fallback-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface-muted);
}

.fallback-row .field-hint {
  margin-top: 2px;
  max-width: 66ch;
}

.fallback-title {
  font-size: 13px;
  font-weight: 650;
}

.rules-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 7px;
  padding: 28px 20px;
  border: 1px dashed var(--border-strong);
  border-radius: 12px;
  color: var(--muted);
  font-size: 12.5px;
  line-height: 1.65;
}

.rules-empty-title {
  font-size: 13.5px;
  font-weight: 650;
  color: var(--ink);
}

.rules-empty p {
  max-width: 46ch;
  margin-bottom: 4px;
}

.rules-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.rule {
  border: 1px solid var(--border-strong);
  border-radius: 13px;
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 13px;
  background: var(--surface);
}

.rule.off {
  background: var(--surface-muted);
}

.rule-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}

.rule-title {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 200px;
}

.rule-no {
  width: 22px;
  height: 22px;
  border-radius: 7px;
  background: var(--ink);
  color: var(--surface);
  display: grid;
  place-items: center;
  font-size: 11.5px;
  font-weight: 650;
  flex: none;
}

.rule.off .rule-no {
  background: var(--surface-strong);
  color: var(--muted);
}

.rule-name {
  flex: 1;
  min-width: 120px;
  border-color: transparent;
  background: transparent;
  font-weight: 650;
  padding-left: 6px;
}

.rule-name:hover,
.rule-name:focus {
  border-color: var(--border-strong);
  background: var(--surface);
}

.rule-tools {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: none;
}

.rule-enable-text {
  font-size: 12px;
  color: var(--muted);
  font-weight: 600;
}

.preset-row {
  display: flex;
  gap: 5px;
  flex-wrap: wrap;
  margin-top: 1px;
}

.preset {
  border: 1px solid var(--border);
  background: var(--surface-muted);
  color: var(--ink-2);
  font-size: 11.5px;
  font-weight: 600;
  border-radius: 999px;
  padding: 2px 9px;
  line-height: 1.55;
  transition:
    background-color 0.14s ease,
    border-color 0.14s ease,
    color 0.14s ease;
}

.preset:hover {
  border-color: var(--border-strong);
  color: var(--ink);
  background: var(--surface);
}

.selected-count {
  font-size: 12px;
  white-space: nowrap;
}

.target-picker {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 7px;
  max-height: 224px;
  overflow-y: auto;
  padding: 2px;
  margin: -2px;
}

.target-opt {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  text-align: left;
  padding: 8px 9px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface);
  transition:
    background-color 0.14s ease,
    border-color 0.14s ease;
  min-width: 0;
}

.target-opt:hover {
  border-color: var(--border-strong);
  background: var(--surface-muted);
}

.target-opt.selected {
  background: var(--brand-soft);
  border-color: var(--brand-line);
}

.target-opt.unusable:not(.selected) {
  background: var(--surface-muted);
}

.opt-order {
  width: 19px;
  height: 19px;
  border-radius: 6px;
  border: 1.5px solid var(--border-strong);
  display: grid;
  place-items: center;
  font-size: 10.5px;
  font-weight: 700;
  color: transparent;
  flex: none;
  margin-top: 1px;
  background: var(--surface);
}

.target-opt.selected .opt-order {
  background: var(--brand);
  border-color: var(--brand-strong);
  color: var(--brand-ink);
}

.opt-main {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.opt-name {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 1px;
  min-width: 0;
  max-width: 100%;
}

.opt-name .mono {
  font-size: 12px;
  font-weight: 650;
  color: var(--ink);
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.opt-account {
  font-size: 11.5px;
  color: var(--muted);
  white-space: normal;
  line-height: 1.4;
}

.opt-sub {
  font-size: 11px;
  color: var(--muted);
  line-height: 1.45;
}

.no-target-hint {
  padding: 11px 13px;
  border: 1px dashed var(--border-strong);
  border-radius: 10px;
  font-size: 12.5px;
  color: var(--muted);
}

/* mappings */
.mappings-wrap {
  margin-top: 16px;
}

.th-hint {
  font-weight: 400;
  font-size: 11px;
  color: var(--muted);
  margin-left: 3px;
}

.inline-num {
  width: 88px;
  height: 32px;
  padding: 0 8px;
  text-align: right;
}

.weight-num {
  width: 76px;
}

.proto-badges {
  display: flex;
  gap: 5px;
  flex-wrap: wrap;
}

.warn-inline {
  color: var(--amber-ink);
  font-weight: 550;
}

.status-cell {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.mapping-foot {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  padding: 12px 18px 14px;
  border-top: 1px solid var(--border);
  font-size: 12px;
  line-height: 1.65;
  color: var(--muted);
}

.mapping-foot svg {
  flex: none;
  margin-top: 2px;
}

/* add modal */
.search-box {
  position: relative;
  display: flex;
  align-items: center;
}

.search-box > svg {
  position: absolute;
  left: 11px;
  color: var(--muted);
  pointer-events: none;
}

.search-box .input {
  padding-left: 34px;
  background: var(--surface-muted);
  border-color: var(--border);
}

.search-box .input:focus {
  background: var(--surface);
}

.pick-loading {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.pick-list {
  display: flex;
  flex-direction: column;
  gap: 7px;
  max-height: 330px;
  overflow-y: auto;
  padding: 2px;
  margin: -2px;
}

.pick-row {
  align-items: flex-start;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: 11px;
  background: var(--surface);
  transition:
    background-color 0.14s ease,
    border-color 0.14s ease;
}

.pick-row:hover {
  border-color: var(--border-strong);
}

.pick-row.checked {
  background: var(--brand-soft);
  border-color: var(--brand-line);
}

.pick-row.off .pick-model {
  color: var(--muted);
}

.pick-main {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.pick-top {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.pick-model {
  font-size: 13px;
  font-weight: 650;
  color: var(--ink);
}

.pick-account {
  font-size: 12px;
  color: var(--muted);
}

.pick-sub {
  font-size: 11.5px;
  color: var(--muted);
}

.pick-none {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 24px 14px;
  border: 1px dashed var(--border-strong);
  border-radius: 11px;
  color: var(--muted);
  font-size: 13px;
}

.add-options {
  padding-top: 2px;
}

.switch-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface-muted);
}

.switch-title {
  font-size: 13.5px;
  font-weight: 650;
  margin-bottom: 2px;
}

@media (max-width: 1180px) {
  .vm-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .vm-side {
    position: static;
  }
  .info-strip {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    row-gap: 16px;
  }
  .info-item:nth-child(3) {
    border-left: none;
  }
  .info-item:nth-child(3),
  .info-item:nth-child(4) {
    padding-top: 2px;
  }
}

@media (max-width: 720px) {
  .info-strip {
    grid-template-columns: minmax(0, 1fr);
    padding: 4px 0;
  }
  .info-item {
    padding: 12px 18px;
  }
  .info-item + .info-item {
    border-left: none;
    border-top: 1px solid var(--border);
  }
  .mode-grid,
  .strategy-grid,
  .target-picker {
    grid-template-columns: minmax(0, 1fr);
  }
  .fallback-row,
  .switch-row {
    flex-direction: column;
  }
}
</style>