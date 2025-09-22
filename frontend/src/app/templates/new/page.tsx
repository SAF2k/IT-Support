'use client';

import { useState } from 'react';
import { formAPI } from '@/lib/api';
import { useRouter } from 'next/navigation';
import {
  Card,
  CardHeader,
  CardContent,
  CardTitle,
} from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

interface FieldDef {
  id: string;
  label: string;
  type: 'text' | 'textarea' | 'number' | 'date';
}

export default function NewTemplatePage() {
  const router = useRouter();

  const [name, setName] = useState('');
  const [version, setVersion] = useState('');
  const [fields, setFields] = useState<FieldDef[]>([]);
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const addField = () => {
    setFields([
      ...fields,
      { id: `field${fields.length + 1}`, label: '', type: 'text' },
    ]);
  };

  const updateField = (index: number, key: keyof FieldDef, value: string) => {
    const updated = [...fields];
    (updated[index] as any)[key] = value;
    setFields(updated);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    setError('');

    try {
      await formAPI.post('/templates', {
        name,
        version,
        fields,
      });
      router.push('/templates');
    } catch {
      setError('Failed to create template.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="p-6 max-w-2xl mx-auto space-y-6">
      <Card>
        <CardHeader>
          <CardTitle>Create New Template</CardTitle>
        </CardHeader>
        <CardContent>
          {error && <p className="text-red-600">{error}</p>}
          <form onSubmit={handleSubmit} className="space-y-4">
            <div>
              <Label htmlFor="name">Name</Label>
              <Input
                id="name"
                value={name}
                onChange={e => setName(e.target.value)}
                required
              />
            </div>
            <div>
              <Label htmlFor="version">Version</Label>
              <Input
                id="version"
                value={version}
                onChange={e => setVersion(e.target.value)}
                required
              />
            </div>
            <div>
              <Label>Fields</Label>
              {fields.map((f, i) => (
                <div key={i} className="grid grid-cols-3 gap-2 mb-2">
                  <Input
                    placeholder="ID"
                    value={f.id}
                    onChange={e => updateField(i, 'id', e.target.value)}
                    required
                  />
                  <Input
                    placeholder="Label"
                    value={f.label}
                    onChange={e => updateField(i, 'label', e.target.value)}
                    required
                  />
                  <select
                    className="border rounded px-2"
                    value={f.type}
                    onChange={e => updateField(i, 'type', e.target.value)}
                  >
                    <option value="text">Text</option>
                    <option value="textarea">Textarea</option>
                    <option value="number">Number</option>
                    <option value="date">Date</option>
                  </select>
                </div>
              ))}
              <Button type="button" onClick={addField}>
                + Add Field
              </Button>
            </div>
            <Button type="submit" disabled={submitting} className="w-full">
              {submitting ? 'Creating…' : 'Create Template'}
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
