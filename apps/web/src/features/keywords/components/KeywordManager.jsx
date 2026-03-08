import { useState } from 'react';
import { Button, TextField, Chip, useToast } from 'trust-ui-react';
import { useKeywords } from '../hooks/useKeywords';
import styles from './KeywordManager.module.css';

export function KeywordManager() {
  const [input, setInput] = useState('');
  const { keywords, addKeyword, removeKeyword, maxKeywords, maxKeywordLength } = useKeywords();
  const { toast } = useToast();

  const handleAdd = () => {
    const trimmed = input.trim();
    if (!trimmed) {
      toast({ variant: 'warning', message: '키워드를 입력해 주세요.' });
      return;
    }
    if (trimmed.length > maxKeywordLength) {
      toast({ variant: 'warning', message: `키워드는 ${maxKeywordLength}자 이하여야 합니다.` });
      return;
    }
    if (keywords.length >= maxKeywords) {
      toast({ variant: 'warning', message: `최대 ${maxKeywords}개까지 추가할 수 있습니다.` });
      return;
    }
    if (keywords.some((k) => k.toLowerCase() === trimmed.toLowerCase())) {
      toast({ variant: 'warning', message: '이미 추가된 키워드입니다.' });
      return;
    }
    addKeyword(trimmed);
    setInput('');
    toast({ variant: 'success', message: `"${trimmed}" 키워드가 추가되었습니다.` });
  };

  const handleRemove = (keyword) => {
    removeKeyword(keyword);
    toast({ variant: 'success', message: `"${keyword}" 키워드가 제거되었습니다.` });
  };

  const handleKeyDown = (e) => {
    if (e.key === 'Enter') {
      e.preventDefault();
      handleAdd();
    }
  };

  const isAtLimit = keywords.length >= maxKeywords;

  return (
    <div className={styles.wrapper}>
      <div className={styles.inputRow}>
        <TextField
          label="키워드 추가"
          placeholder="관심 키워드를 입력하세요"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={handleKeyDown}
          fullWidth
          error={isAtLimit}
          errorMessage={isAtLimit ? `최대 ${maxKeywords}개까지 추가 가능합니다` : undefined}
        />
        <Button
          variant="primary"
          onClick={handleAdd}
          disabled={!input.trim() || isAtLimit}
          className={styles.addButton}
        >
          추가
        </Button>
      </div>
      {keywords.length > 0 && (
        <div className={styles.chips}>
          {keywords.map((kw) => (
            <Chip key={kw} variant="secondary" onDelete={() => handleRemove(kw)}>
              {kw}
            </Chip>
          ))}
        </div>
      )}
    </div>
  );
}
