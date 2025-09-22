-- 1. Extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- 2. Users (no FKs yet)
CREATE TABLE IF NOT EXISTS users (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  employee_id TEXT NOT NULL UNIQUE,
  email TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  first_name TEXT NOT NULL,
  last_name TEXT NOT NULL,
  role TEXT NOT NULL DEFAULT 'employee',
  hire_date DATE NOT NULL,
  termination_date DATE,
  status TEXT NOT NULL DEFAULT 'active',
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- 3. Departments
CREATE TABLE IF NOT EXISTS departments (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  name TEXT NOT NULL,
  code TEXT NOT NULL UNIQUE,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- 4. Alter users to add FKs
ALTER TABLE users
  ADD COLUMN department_id UUID,
  ADD COLUMN manager_id UUID;

ALTER TABLE users
  ADD CONSTRAINT fk_users_departments
    FOREIGN KEY (department_id) REFERENCES departments(id),
  ADD CONSTRAINT fk_users_manager
    FOREIGN KEY (manager_id) REFERENCES users(id);

-- 5. Asset Categories
CREATE TABLE IF NOT EXISTS asset_categories (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  name TEXT NOT NULL UNIQUE,
  description TEXT,
  parent_category_id UUID REFERENCES asset_categories(id),
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- 6. Asset Models
CREATE TABLE IF NOT EXISTS asset_models (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  category_id UUID NOT NULL REFERENCES asset_categories(id),
  manufacturer TEXT NOT NULL,
  model_name TEXT NOT NULL,
  model_number TEXT,
  specifications JSONB,
  default_warranty_months INT DEFAULT 12,
  expected_lifespan_months INT,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  UNIQUE(manufacturer, model_name, model_number)
);

-- 7. Assets
CREATE TABLE IF NOT EXISTS assets (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  asset_tag TEXT NOT NULL UNIQUE,
  model_id UUID NOT NULL REFERENCES asset_models(id),
  serial_number TEXT,
  purchase_date DATE,
  purchase_price NUMERIC(12,2),
  warranty_expiry DATE,
  status TEXT NOT NULL DEFAULT 'available',
  condition TEXT NOT NULL DEFAULT 'new',
  location TEXT,
  notes TEXT,
  custom_fields JSONB,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- 8. Asset Assignments
CREATE TABLE IF NOT EXISTS asset_assignments (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  asset_id UUID NOT NULL REFERENCES assets(id),
  employee_id UUID NOT NULL REFERENCES users(id),
  assigned_date DATE NOT NULL,
  expected_return_date DATE,
  actual_return_date DATE,
  assignment_reason TEXT,
  return_reason TEXT,
  condition_at_assignment TEXT,
  condition_at_return TEXT,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- 9. Asset Condition Logs
CREATE TABLE IF NOT EXISTS asset_condition_logs (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  asset_id UUID NOT NULL REFERENCES assets(id),
  previous_condition TEXT,
  new_condition TEXT NOT NULL,
  changed_by UUID NOT NULL REFERENCES users(id),
  change_reason TEXT,
  damage_description TEXT,
  repair_estimate NUMERIC(12,2),
  photos TEXT[],
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- 10. Form Templates
CREATE TABLE IF NOT EXISTS form_templates (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  name TEXT NOT NULL,
  version TEXT NOT NULL,
  form_type TEXT NOT NULL,
  configuration JSONB NOT NULL,
  workflow_config JSONB NOT NULL,
  is_active BOOLEAN NOT NULL DEFAULT true,
  created_by UUID NOT NULL REFERENCES users(id),
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  updated_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  UNIQUE(name, version)
);

-- 11. Form Submissions
CREATE TABLE IF NOT EXISTS form_submissions (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  template_id UUID NOT NULL REFERENCES form_templates(id),
  employee_id UUID NOT NULL REFERENCES users(id),
  submission_data JSONB NOT NULL,
  status TEXT NOT NULL DEFAULT 'draft',
  current_step TEXT,
  submitted_at TIMESTAMP WITH TIME ZONE,
  completed_at TIMESTAMP WITH TIME ZONE,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- 12. Form Workflow History
CREATE TABLE IF NOT EXISTS form_workflow_history (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  submission_id UUID NOT NULL REFERENCES form_submissions(id),
  from_step TEXT,
  to_step TEXT NOT NULL,
  action TEXT NOT NULL,
  performed_by UUID NOT NULL REFERENCES users(id),
  comments TEXT,
  performed_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- 13. Exit Processes
CREATE TABLE IF NOT EXISTS exit_processes (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  employee_id UUID NOT NULL REFERENCES users(id),
  form_submission_id UUID REFERENCES form_submissions(id),
  initiated_by UUID NOT NULL REFERENCES users(id),
  last_working_day DATE,
  exit_reason TEXT,
  status TEXT NOT NULL DEFAULT 'initiated',
  hr_cleared BOOLEAN NOT NULL DEFAULT false,
  it_cleared BOOLEAN NOT NULL DEFAULT false,
  assets_returned BOOLEAN NOT NULL DEFAULT false,
  manager_approved BOOLEAN NOT NULL DEFAULT false,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- 14. Notifications
CREATE TABLE IF NOT EXISTS notifications (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id UUID NOT NULL REFERENCES users(id),
  type TEXT NOT NULL,
  title TEXT NOT NULL,
  message TEXT NOT NULL,
  data JSONB,
  sent_via TEXT[] NOT NULL DEFAULT ARRAY['in_app'],
  read BOOLEAN NOT NULL DEFAULT false,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- 15. Audit Logs
CREATE TABLE IF NOT EXISTS audit_logs (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  entity_type TEXT NOT NULL,
  entity_id UUID NOT NULL,
  action TEXT NOT NULL,
  performed_by UUID REFERENCES users(id),
  old_values JSONB,
  new_values JSONB,
  ip_address INET,
  user_agent TEXT,
  performed_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_users_employee_id ON users(employee_id);
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_assets_status ON assets(status);
CREATE INDEX IF NOT EXISTS idx_assets_condition ON assets(condition);
CREATE INDEX IF NOT EXISTS idx_assignments_employee ON asset_assignments(employee_id);
CREATE INDEX IF NOT EXISTS idx_assignments_asset ON asset_assignments(asset_id);
CREATE INDEX IF NOT EXISTS idx_submissions_employee ON form_submissions(employee_id);
CREATE INDEX IF NOT EXISTS idx_submissions_status ON form_submissions(status);
CREATE INDEX IF NOT EXISTS idx_audit_entity ON audit_logs(entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_notifications_user_read ON notifications(user_id, read);
