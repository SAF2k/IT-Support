'use client'

import { useEffect, useState } from 'react';
import { formAPI } from '@/lib/api';
import { useRouter, useParams } from 'next/navigation';
import {
  Card,
  CardHeader,
  CardContent,
  CardTitle,
} from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';

interface TemplateField {
  id: string;
  label: string;
  type: 'text' | 'textarea' | 'number' | 'date';
}

interface Template {
  id: string;
  name: string;
  version: string;
  fields: TemplateField[];
}

export default function FillFormPage() {
    const { id: templateId } = useParams()!;
    const router = useRouter();
  
    const [template, setTemplate] = useState<Template|null>(null);
    const [values, setValues] = useState<Record<string,string>>({});
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');
    const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    async function loadTemplate() {
      try {
        const res = await formAPI.get<Template>(`/templates/${templateId}`);
        setTemplate(res.data);
        const initial: Record<string, string> = {};
        res.data.fields.forEach(f => (initial[f.id] = ''));
        setValues(initial);
      } catch {
        setError('Failed to load form template.');
      } finally {
        setLoading(false);
      }
    }
    loadTemplate();
  }, [templateId]);

  const handleChange = (fieldId: string, v: string) => {
    setValues(prev => ({ ...prev, [fieldId]: v }));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    setError('');
    try {
      await formAPI.post('/submissions', {
        template_id: templateId,
        employee_id: 'current-user-id',
        data: JSON.stringify(values),
      });
      router.push('/dashboard');
    } catch {
      setError('Submission failed. Please try again.');
    } finally {
      setSubmitting(false);
    }
  };

  if (loading) return <p>Loading form…</p>;
  if (error) return <p className="text-red-600">{error}</p>;
  if (!template) return <p>Form template not found.</p>;

  return (
    <div className="p-6 max-w-2xl mx-auto space-y-4">
      <Card>
        <CardHeader>
          <CardTitle>
            {template.name} (v{template.version})
          </CardTitle>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit} className="space-y-4">
            {template.fields.map(f => (
              <div key={f.id}>
                <Label htmlFor={f.id}>{f.label}</Label>
                {f.type === 'textarea' ? (
                  <Textarea
                    id={f.id}
                    value={values[f.id]}
                    onChange={e => handleChange(f.id, e.target.value)}
                    required
                  />
                ) : (
                  <Input
                    id={f.id}
                    type={f.type}
                    value={values[f.id]}
                    onChange={e => handleChange(f.id, e.target.value)}
                    required
                  />
                )}
              </div>
            ))}
            <Button type="submit" disabled={submitting} className="w-full">
              {submitting ? 'Submitting…' : 'Submit'}
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
